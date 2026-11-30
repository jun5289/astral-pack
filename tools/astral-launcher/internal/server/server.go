// Package server keeps a dedicated server folder's mods in step with the same
// manifest the players' launcher uses, and prepares the Fabric server jar.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"astral-patcher/internal/patch"
)

// Config is server-updater.json.
type Config struct {
	ManifestURL string `json:"manifestUrl"`
	FabricMeta  string `json:"fabricMeta,omitempty"`
}

// LoadConfig reads server-updater.json from dir.
func LoadConfig(dir string) (*Config, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "server-updater.json"))
	if err != nil {
		return nil, fmt.Errorf("server-updater.json 을 찾을 수 없습니다: %w", err)
	}
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("server-updater.json 형식 오류: %w", err)
	}
	if !strings.HasPrefix(c.ManifestURL, "https://") && !strings.HasPrefix(c.ManifestURL, "http://") {
		return nil, errors.New("server-updater.json 의 manifestUrl 이 올바르지 않습니다")
	}
	if c.FabricMeta == "" {
		c.FabricMeta = patch.DefaultFabricMeta
	}
	return &c, nil
}

// ServerJar is the file start.bat / start.sh runs.
const ServerJar = "fabric-server-launch.jar"

// ExtraModsDir holds server-only mods the operator adds by hand.
const ExtraModsDir = "extra-mods"

// Result summarises one server update.
type Result struct {
	Manifest   *patch.Manifest
	Sync       *patch.SyncResult
	Extras     []string
	JarUpdated bool
}

// Update syncs server-side mods, copies extra-mods into mods and makes sure
// the Fabric server launcher jar matches the manifest. The world, configs and
// server.properties are never touched.
func Update(ctx context.Context, dir string, c *Config, client *http.Client, report patch.Reporter) (*Result, error) {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Minute}
	}
	emit := func(e patch.Event) {
		if report != nil {
			report(e)
		}
	}
	emit(patch.Event{Type: "status", Message: "업데이트 목록 확인 중..."})
	m, err := patch.FetchManifest(ctx, client, c.ManifestURL, time.Now())
	if err != nil {
		return nil, err
	}
	if !m.SideInfo {
		return nil, errors.New("업데이트 목록에 클라이언트 전용 모드 구분 정보가 없습니다. 새 astral-packtool.exe 로 manifest.json 을 다시 만들어 Push 해주세요")
	}

	extras, err := listExtras(dir)
	if err != nil {
		return nil, err
	}
	var keep []string
	for _, e := range extras {
		keep = append(keep, "mods/"+e)
	}
	for _, f := range m.Files {
		for _, k := range keep {
			if strings.EqualFold(f.Path, k) && f.ForSide("server") {
				return nil, fmt.Errorf("extra-mods 의 %s 가 업데이트 목록에도 있습니다. extra-mods 에서 지워주세요", f.Path)
			}
		}
	}

	s := &patch.Syncer{Client: client, InstanceDir: dir, Report: report, Side: "server", Keep: keep}
	res, err := s.Sync(ctx, m)
	if err != nil {
		return nil, err
	}

	for _, e := range extras {
		src := filepath.Join(dir, ExtraModsDir, e)
		dst := filepath.Join(dir, "mods", e)
		same, err := sameFile(src, dst)
		if err != nil {
			return nil, err
		}
		if !same {
			if err := copyFile(src, dst); err != nil {
				return nil, fmt.Errorf("extra-mods/%s 복사 실패: %w", e, err)
			}
		}
	}

	emit(patch.Event{Type: "status", Message: "Fabric 서버 " + m.FabricLoader + " 확인 중..."})
	updated, err := ensureServerJar(ctx, client, c.FabricMeta, dir, m.Minecraft, m.FabricLoader)
	if err != nil {
		return nil, err
	}
	return &Result{Manifest: m, Sync: res, Extras: extras, JarUpdated: updated}, nil
}

func listExtras(dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(dir, ExtraModsDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".jar") {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

// ensureServerJar downloads the Fabric server launcher for mc/loader using the
// newest stable installer, unless the recorded version already matches.
func ensureServerJar(ctx context.Context, client *http.Client, meta, dir, mc, loader string) (bool, error) {
	stamp := filepath.Join(dir, ".fabric-server-version")
	want := mc + "/" + loader
	if b, err := os.ReadFile(stamp); err == nil && strings.TrimSpace(string(b)) == want {
		if _, err := os.Stat(filepath.Join(dir, ServerJar)); err == nil {
			return false, nil
		}
	}

	var installers []struct {
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
	}
	if err := getJSON(ctx, client, meta+"/v2/versions/installer", &installers); err != nil {
		return false, fmt.Errorf("Fabric 설치 정보 조회 실패: %w", err)
	}
	installer := ""
	for _, in := range installers {
		if in.Stable {
			installer = in.Version
			break
		}
	}
	if installer == "" {
		return false, errors.New("Fabric 설치 정보에 안정 버전이 없습니다")
	}

	u := fmt.Sprintf("%s/v2/versions/loader/%s/%s/%s/server/jar", meta,
		url.PathEscape(mc), url.PathEscape(loader), url.PathEscape(installer))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return false, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("Fabric 서버 다운로드 실패: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("Fabric %s / 마인크래프트 %s 서버 파일을 받을 수 없습니다 (HTTP %d)", loader, mc, resp.StatusCode)
	}
	tmp := filepath.Join(dir, ServerJar+".part")
	out, err := os.Create(tmp)
	if err != nil {
		return false, err
	}
	n, copyErr := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil || n < 1024 {
		os.Remove(tmp)
		return false, fmt.Errorf("Fabric 서버 파일 다운로드가 불완전합니다: %v", errors.Join(copyErr, closeErr))
	}
	if err := os.Rename(tmp, filepath.Join(dir, ServerJar)); err != nil {
		os.Remove(tmp)
		return false, fmt.Errorf("%s 교체 실패 — 서버가 켜져 있으면 끄고 다시 실행하세요: %w", ServerJar, err)
	}
	return true, os.WriteFile(stamp, []byte(want+"\n"), 0o644)
}

func getJSON(ctx context.Context, client *http.Client, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

// EULAAccepted reports whether eula.txt contains eula=true.
func EULAAccepted(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, "eula.txt"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.EqualFold(strings.TrimSpace(line), "eula=true") {
			return true
		}
	}
	return false
}

// AcceptEULA writes eula.txt after the operator agreed in the console.
func AcceptEULA(dir string, now time.Time) error {
	content := "#By changing the setting below to TRUE you are indicating your agreement to our EULA (https://aka.ms/MinecraftEULA).\n#" +
		now.Format(time.RFC1123) + "\neula=true\n"
	return os.WriteFile(filepath.Join(dir, "eula.txt"), []byte(content), 0o644)
}

func sameFile(a, b string) (bool, error) {
	if _, err := os.Stat(b); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	ha, err := patch.FileSHA256(a)
	if err != nil {
		return false, err
	}
	hb, err := patch.FileSHA256(b)
	if err != nil {
		return false, err
	}
	return ha == hb, nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
