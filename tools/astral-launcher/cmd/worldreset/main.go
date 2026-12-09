// Command worldreset resets chosen dimensions of a Minecraft server world by
// moving their region data into a timestamped backup folder. Nothing is
// deleted: moving the folders back restores the old terrain.
package main

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type dimension struct {
	ID      string   // e.g. minecraft:overworld, mymod:flatland
	Label   string   // human readable
	Targets []string // absolute folders that get moved
	Size    int64
	ModTime time.Time
}

func main() {
	in := bufio.NewReader(os.Stdin)
	code := run(in, os.Stdout, os.Args[1:])
	if runtime.GOOS == "windows" {
		fmt.Println()
		fmt.Println("Enter 를 누르면 창이 닫힙니다.")
		in.ReadString('\n')
	}
	os.Exit(code)
}

func run(in *bufio.Reader, out io.Writer, args []string) int {
	p := func(format string, a ...any) { fmt.Fprintf(out, format, a...) }
	p("=== ASTRAL 월드 차원 초기화 ===\n")
	p("선택하지 않은 차원의 지형을 백업 폴더로 옮겨서, 다음 서버 실행 때 새 지형이 생성되게 합니다.\n")
	p("플레이어 데이터(인벤토리·직업·돈), level.dat, 설정 파일은 건드리지 않습니다.\n\n")

	serverDir, err := findServerDir(in, out, args)
	if err != nil {
		p("오류: %v\n", err)
		return 1
	}
	worldName := levelName(filepath.Join(serverDir, "server.properties"))
	world := filepath.Join(serverDir, worldName)
	if st, err := os.Stat(world); err != nil || !st.IsDir() {
		p("오류: 월드 폴더를 찾지 못했습니다: %s\n", world)
		return 1
	}
	p("서버 폴더: %s\n월드 폴더: %s\n\n", serverDir, world)

	if err := checkNotRunning(world); err != nil {
		p("오류: %v\n", err)
		return 1
	}

	dims := discover(world)
	if len(dims) == 0 {
		p("초기화할 수 있는 차원을 찾지 못했습니다.\n")
		return 1
	}
	p("발견한 차원 (최근 수정 시각 = 마지막으로 그 차원에서 지형이 저장된 때):\n")
	for i, d := range dims {
		hint := ""
		if looksLikeFlat(d.ID) {
			hint = "   <- 이름상 평지/야생 후보"
		}
		p("  [%2d] %-45s %8s  최근 수정 %s%s\n", i+1, d.Label, humanSize(d.Size), d.ModTime.Format("2006-01-02 15:04"), hint)
	}
	if packs := listDir(filepath.Join(world, "datapacks")); len(packs) > 0 {
		p("\n월드 데이터팩: %s\n", strings.Join(packs, ", "))
	}
	p("\n※ 평지 차원이 서버 mods 폴더에 직접 넣은 모드에서 온다면, 그 jar 를 extra-mods 폴더로 옮겨 두세요.\n")
	p("  (start.bat 업데이터가 목록에 없는 mods 의 jar 를 빼 버립니다.)\n\n")

	keep, err := askKeep(in, out, len(dims))
	if err != nil {
		p("오류: %v\n", err)
		return 1
	}
	var reset []dimension
	p("\n남길 차원:\n")
	for i, d := range dims {
		if keep[i] {
			p("  유지   %s\n", d.Label)
		} else {
			reset = append(reset, d)
		}
	}
	if len(reset) == 0 {
		p("초기화할 차원이 없습니다. 종료합니다.\n")
		return 0
	}
	p("\n초기화할 차원:\n")
	for _, d := range reset {
		p("  초기화 %s\n", d.Label)
	}
	p("\n진행하려면  초기화  라고 입력하세요 (다른 입력은 취소): ")
	ans, _ := in.ReadString('\n')
	if strings.TrimSpace(ans) != "초기화" {
		p("취소했습니다. 아무것도 바뀌지 않았습니다.\n")
		return 0
	}

	backup := filepath.Join(serverDir, "dimension-reset-backup-"+time.Now().Format("20060102-150405"))
	var log strings.Builder
	log.WriteString("ASTRAL 월드 차원 초기화 기록\n")
	log.WriteString("되돌리려면: 서버를 끈 뒤 이 폴더 안의 내용을 같은 경로 그대로 서버 폴더로 다시 옮기세요.\n\n")
	moved := 0
	for _, d := range reset {
		for _, t := range d.Targets {
			rel, err := filepath.Rel(serverDir, t)
			if err != nil {
				p("오류: %v\n", err)
				return 1
			}
			dest := filepath.Join(backup, rel)
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				p("오류: 백업 폴더를 만들지 못했습니다: %v\n", err)
				return 1
			}
			if err := os.Rename(t, dest); err != nil {
				p("오류: %s 를 옮기지 못했습니다: %v\n", rel, err)
				p("지금까지 옮긴 것은 %s 에 있습니다.\n", backup)
				writeLog(backup, log.String())
				return 1
			}
			log.WriteString(fmt.Sprintf("%s  ->  %s\n", rel, filepath.Join(filepath.Base(backup), rel)))
			moved++
		}
	}
	writeLog(backup, log.String())
	p("\n완료: 폴더 %d개를 옮겼습니다.\n원본 보관 위치: %s\n", moved, backup)
	p("이제 서버를 켜면 초기화한 차원에 새 지형이 생성됩니다.\n")
	if !keep[0] && dims[0].ID == "minecraft:overworld" {
		p("메인 월드를 초기화했으니, 접속 후 원하는 위치에서 /setworldspawn 으로 스폰을 다시 잡아 주세요.\n")
	}
	return 0
}

func writeLog(dir, s string) {
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "초기화-기록.txt"), []byte("\ufeff"+strings.ReplaceAll(s, "\n", "\r\n")), 0o644)
}

func findServerDir(in *bufio.Reader, out io.Writer, args []string) (string, error) {
	var cands []string
	if len(args) > 0 {
		cands = append(cands, args[0])
	}
	if exe, err := os.Executable(); err == nil {
		cands = append(cands, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		cands = append(cands, wd)
	}
	for _, c := range cands {
		if isServerDir(c) {
			return filepath.Abs(c)
		}
	}
	fmt.Fprintf(out, "이 프로그램 옆에 server.properties 가 없습니다.\n서버 폴더 경로를 붙여넣고 Enter (예: C:\\Users\\User\\Desktop\\서버-1.9-월드포함): ")
	line, _ := in.ReadString('\n')
	line = strings.Trim(strings.TrimSpace(line), `"'`)
	if line != "" && isServerDir(line) {
		return filepath.Abs(line)
	}
	return "", fmt.Errorf("server.properties 가 있는 서버 폴더를 찾지 못했습니다")
}

func isServerDir(d string) bool {
	st, err := os.Stat(filepath.Join(d, "server.properties"))
	return err == nil && !st.IsDir()
}

func levelName(props string) string {
	b, err := os.ReadFile(props)
	if err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if v, ok := strings.CutPrefix(line, "level-name="); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
	}
	return "world"
}

// checkNotRunning refuses to continue while the server holds the world open.
// On Windows a folder with open files cannot be renamed, so a rename round
// trip is a reliable test. Elsewhere we just ask.
func checkNotRunning(world string) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	probe := world + ".astral-check"
	if err := os.Rename(world, probe); err != nil {
		return fmt.Errorf("월드 폴더가 사용 중입니다. 서버(그리고 월드를 연 다른 프로그램)를 완전히 끈 뒤 다시 실행하세요")
	}
	if err := os.Rename(probe, world); err != nil {
		return fmt.Errorf("월드 폴더 이름을 되돌리지 못했습니다. %s 를 %s 로 직접 바꿔 주세요: %v", probe, world, err)
	}
	return nil
}

func discover(world string) []dimension {
	var dims []dimension
	add := func(id, label string, targets ...string) {
		var ex []string
		for _, t := range targets {
			if _, err := os.Stat(t); err == nil {
				ex = append(ex, t)
			}
		}
		if len(ex) == 0 {
			return
		}
		d := dimension{ID: id, Label: label, Targets: ex}
		for _, t := range ex {
			s, m := dirStats(t)
			d.Size += s
			if m.After(d.ModTime) {
				d.ModTime = m
			}
		}
		dims = append(dims, d)
	}
	add("minecraft:overworld", "메인 월드 (minecraft:overworld)",
		filepath.Join(world, "region"), filepath.Join(world, "entities"), filepath.Join(world, "poi"))
	add("minecraft:the_nether", "네더 (minecraft:the_nether)", filepath.Join(world, "DIM-1"))
	add("minecraft:the_end", "엔드 (minecraft:the_end)", filepath.Join(world, "DIM1"))

	root := filepath.Join(world, "dimensions")
	var mods []string
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || path == root {
			return nil
		}
		if st, err := os.Stat(filepath.Join(path, "region")); err == nil && st.IsDir() {
			mods = append(mods, path)
			return filepath.SkipDir
		}
		return nil
	})
	sort.Strings(mods)
	for _, m := range mods {
		rel, _ := filepath.Rel(root, m)
		parts := strings.Split(filepath.ToSlash(rel), "/")
		id := parts[0]
		if len(parts) > 1 {
			id += ":" + strings.Join(parts[1:], "/")
		}
		add(id, id, m)
	}
	return dims
}

func dirStats(root string) (int64, time.Time) {
	var size int64
	var newest time.Time
	filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			size += info.Size()
			if info.ModTime().After(newest) {
				newest = info.ModTime()
			}
		}
		return nil
	})
	return size, newest
}

func looksLikeFlat(id string) bool {
	l := strings.ToLower(id)
	for _, k := range []string{"flat", "plain", "wild", "평지", "야생", "resource", "mining"} {
		if strings.Contains(l, k) {
			return true
		}
	}
	return false
}

func askKeep(in *bufio.Reader, out io.Writer, n int) (map[int]bool, error) {
	fmt.Fprintf(out, "남길 차원의 번호를 입력하세요 (여러 개면 쉼표로, 예: 5): ")
	line, _ := in.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, fmt.Errorf("번호를 입력하지 않아 취소했습니다")
	}
	keep := map[int]bool{}
	for _, f := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		v, err := strconv.Atoi(f)
		if err != nil || v < 1 || v > n {
			return nil, fmt.Errorf("잘못된 번호: %q (1~%d)", f, n)
		}
		keep[v-1] = true
	}
	return keep, nil
}

func listDir(d string) []string {
	es, err := os.ReadDir(d)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

func humanSize(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1fGB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.0fMB", float64(n)/(1<<20))
	default:
		return fmt.Sprintf("%.0fKB", float64(n)/(1<<10))
	}
}
