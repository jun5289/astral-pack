//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"

	"astral-patcher/internal/patch"
)

const webview2Download = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"

type app struct {
	w       webview2.WebView
	cfg     *patch.Config
	cfgErr  error
	mu      sync.Mutex
	running bool
	ready   bool
	gameDir string
}

func runUI(cfg *patch.Config, cfgErr error) error {
	title := "ASTRAL CLASS"
	if cfg != nil {
		title = cfg.Title
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(logDir(), "webview"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: title + " Launcher", Width: 920, Height: 580, Center: true,
		},
	})
	if w == nil {
		messageBox("ASTRAL Launcher",
			"실행기 화면을 띄우는 데 필요한 Microsoft Edge WebView2 런타임이 없습니다.\n확인을 누르면 설치 페이지가 열립니다. 설치 후 다시 실행해 주세요.")
		openURL(webview2Download)
		return nil
	}
	defer w.Destroy()
	w.SetSize(920, 580, webview2.HintFixed)

	a := &app{w: w, cfg: cfg, cfgErr: cfgErr}
	must(w.Bind("getInfo", a.getInfo))
	must(w.Bind("startUpdate", a.startUpdate))
	must(w.Bind("launchGame", a.launchGame))
	must(w.Bind("openGameFolder", a.openGameFolder))
	must(w.Bind("chooseGameFolder", a.chooseGameFolder))
	must(w.Bind("openLogFolder", func() error { return openFolder(logDir()) }))
	must(w.Bind("openLink", func(u string) error {
		if !strings.HasPrefix(u, "https://") {
			return errors.New("https 링크만 열 수 있습니다")
		}
		return openURL(u)
	}))
	w.SetHtml(indexHTML)
	w.Run()
	return nil
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func (a *app) emit(e patch.Event) {
	if e.Type != "progress" {
		log.Printf("[%s] %s", e.Type, e.Message)
	}
	b, _ := json.Marshal(e)
	a.w.Dispatch(func() { a.w.Eval("window.onLauncherEvent && window.onLauncherEvent(" + string(b) + ")") })
}

func (a *app) getInfo() map[string]any {
	info := map[string]any{"launcherVersion": patch.LauncherVersion, "title": "ASTRAL CLASS"}
	if a.cfg != nil {
		info["title"] = a.cfg.Title
		_, gameDir, _ := a.cfg.Paths()
		info["gameDir"] = gameDir
	}
	if a.cfgErr != nil {
		info["configError"] = a.cfgErr.Error()
	}
	return info
}

func (a *app) startUpdate() error {
	if a.cfgErr != nil {
		return a.cfgErr
	}
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return nil
	}
	a.running, a.ready = true, false
	a.mu.Unlock()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("panic: %v", r)
				a.emit(patch.Event{Type: "error", Message: fmt.Sprint("예상치 못한 오류: ", r)})
			}
			a.mu.Lock()
			a.running = false
			a.mu.Unlock()
		}()
		if processRunning("MinecraftLauncher.exe") {
			a.emit(patch.Event{Type: "error", Message: "공식 마인크래프트 런처가 켜져 있습니다. 런처를 완전히 닫은 뒤 [다시 확인]을 눌러주세요."})
			return
		}
		out, err := patch.Update(context.Background(), a.cfg, nil, a.emit)
		if err != nil {
			a.emit(patch.Event{Type: "error", Message: err.Error()})
			return
		}
		a.mu.Lock()
		a.ready, a.gameDir = true, out.GameDir
		a.mu.Unlock()

		summary := fmt.Sprintf("최신 버전 %s 준비 완료", out.Manifest.PackVersion)
		if n := len(out.Sync.Downloaded); n > 0 {
			summary += fmt.Sprintf(" (파일 %d개 업데이트)", n)
		}
		done := map[string]any{"type": "done", "message": summary, "packVersion": out.Manifest.PackVersion}
		if s := out.Manifest.Server; s != nil && s.Address != "" {
			done["server"] = s.Name
			if s.ManualConnect {
				done["manualConnectAddress"] = s.Address
			}
			if s.Name == "" {
				done["server"] = s.Address
			}
		}
		if out.NewerApp && out.Manifest.Launcher != nil {
			done["launcherUpdate"] = map[string]string{"version": out.Manifest.Launcher.Version, "url": out.Manifest.Launcher.DownloadURL}
		}
		b, _ := json.Marshal(done)
		log.Printf("[done] %s", summary)
		a.w.Dispatch(func() { a.w.Eval("window.onLauncherEvent(" + string(b) + ")") })
	}()
	return nil
}

func (a *app) launchGame() (string, error) {
	a.mu.Lock()
	ready := a.ready
	a.mu.Unlock()
	if !ready {
		return "", errors.New("업데이트가 끝난 뒤 시작할 수 있습니다")
	}
	if processRunning("MinecraftLauncher.exe") || processRunning("Minecraft.exe") {
		return "running", nil
	}
	paths := patch.LauncherCandidates(os.Getenv)
	if a.cfg.LauncherPath != "" {
		paths = append([]string{a.cfg.LauncherPath}, paths...)
	}
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			log.Printf("공식 런처 실행: %s", p)
			if err := exec.Command(p).Start(); err != nil {
				return "", fmt.Errorf("공식 런처 실행 실패: %w", err)
			}
			return "classic", nil
		}
	}
	// Microsoft Store / Xbox app build.
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		if _, err := os.Stat(filepath.Join(local, "Packages", "Microsoft.4297127D64EC6_8wekyb3d8bbwe")); err == nil {
			log.Printf("공식 런처(스토어판) 실행")
			if err := exec.Command("explorer.exe", `shell:AppsFolder\Microsoft.4297127D64EC6_8wekyb3d8bbwe!Minecraft`).Start(); err != nil {
				return "", fmt.Errorf("공식 런처 실행 실패: %w", err)
			}
			return "store", nil
		}
	}
	openURL("https://www.minecraft.net/download")
	return "", errors.New("공식 마인크래프트 런처를 찾지 못했습니다. 열린 페이지에서 설치한 뒤 다시 시도해 주세요")
}

func (a *app) openGameFolder() error {
	a.mu.Lock()
	dir := a.gameDir
	a.mu.Unlock()
	if dir == "" && a.cfg != nil {
		_, dir, _ = a.cfg.Paths()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return openFolder(dir)
}

func (a *app) chooseGameFolder() (string, error) {
	if a.cfgErr != nil {
		return "", a.cfgErr
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running {
		return "", errors.New("업데이트가 끝난 뒤 설치 위치를 변경할 수 있습니다")
	}
	parent, err := browseFolder(a.w.Window())
	if err != nil || parent == "" {
		return "", err
	}
	dir := filepath.Join(parent, a.cfg.GameFolder)
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("게임 폴더를 만들 수 없습니다: %w", err)
	}
	if err := patch.SaveGameDir(filepath.Dir(exe), dir); err != nil {
		return "", fmt.Errorf("설치 위치를 저장할 수 없습니다: %w", err)
	}
	a.cfg.GameDir, a.gameDir, a.ready = dir, dir, false
	return dir, nil
}

func browseFolder(owner unsafe.Pointer) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := syscall.NewLazyDLL("ole32.dll")
	flags := uint32(1) // BIF_RETURNONLYFSDIRS
	if result, _, _ := ole.NewProc("OleInitialize").Call(0); result == 0 || result == 1 {
		defer ole.NewProc("OleUninitialize").Call()
		flags |= 0x40 // BIF_NEWDIALOGSTYLE
	}

	type browseInfo struct {
		owner, root uintptr
		displayName *uint16
		title       *uint16
		flags       uint32
		callback    uintptr
		param       uintptr
		image       int32
	}
	title, _ := syscall.UTF16PtrFromString("ASTRAL 게임 폴더를 만들 위치를 선택하세요")
	var displayName [syscall.MAX_PATH]uint16
	info := browseInfo{owner: uintptr(owner), displayName: &displayName[0], title: title, flags: flags}
	shell := syscall.NewLazyDLL("shell32.dll")
	item, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	if item == 0 {
		return "", nil
	}
	defer ole.NewProc("CoTaskMemFree").Call(item)
	var path [syscall.MAX_PATH]uint16
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(item, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return "", errors.New("선택한 항목의 폴더 경로를 확인할 수 없습니다")
	}
	return syscall.UTF16ToString(path[:]), nil
}

func openFolder(dir string) error { return exec.Command("explorer.exe", dir).Start() }

func openURL(u string) error {
	return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u).Start()
}

func processRunning(image string) bool {
	cmd := exec.Command("tasklist.exe", "/FI", "IMAGENAME eq "+image, "/NH", "/FO", "CSV")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), strings.ToLower(`"`+image+`"`))
}

func messageBox(title, text string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	proc.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x40)
}

func fatal(err error) { messageBox("ASTRAL Launcher", err.Error()) }
