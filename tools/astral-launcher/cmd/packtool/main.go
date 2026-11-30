// astral-packtool: double-click inside the pack folder to regenerate
// manifest.json from pack.json, notice.txt and files/.
package main

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"astral-patcher/internal/packtool"
)

func main() {
	root := packRoot()
	fmt.Println("ASTRAL 업데이트 목록 생성기")
	fmt.Println("팩 폴더:", root)
	fmt.Println()

	client := &http.Client{Timeout: 5 * time.Minute}
	m, rep, err := packtool.Build(context.Background(), root, client, func(s string) { fmt.Println(s) })
	code := 0
	switch {
	case err != nil:
		fmt.Println("\n[실패]", err)
		code = 1
	default:
		if err := packtool.Write(root, m); err != nil {
			fmt.Println("\n[실패] manifest.json 저장:", err)
			code = 1
			break
		}
		fmt.Printf("\n[완료] manifest.json 생성 — 버전 %s, 파일 %d개\n", m.PackVersion, len(m.Files))
		if len(rep.FromModrinth) > 0 {
			fmt.Printf("\n[Modrinth 원본 링크] %d개 — GitHub에 올리지 않아도 됩니다\n", len(rep.FromModrinth))
		}
		if len(rep.AutoUploaded) > 0 {
			fmt.Printf("\n[GitHub 업로드 필요] %d개 — auto\\mods 폴더에 복사됨 (Modrinth에 없는 파일)\n", len(rep.AutoUploaded))
			for _, n := range rep.AutoUploaded {
				fmt.Println("   -", n)
			}
			fmt.Println("   * 다른 사람이 만든 모드는 배포 허락(라이선스)을 확인하세요.")
		}
		if len(rep.ClientOnly) > 0 {
			sort.Strings(rep.ClientOnly)
			fmt.Printf("\n[클라이언트 전용 — 서버에는 설치 안 함] %d개\n   %s\n", len(rep.ClientOnly), strings.Join(rep.ClientOnly, ", "))
		}
		if len(rep.Excluded) > 0 {
			fmt.Println("\n[제외됨]", strings.Join(rep.Excluded, ", "))
		}
		for _, w := range rep.Warnings {
			fmt.Println("[주의]", w)
		}
		fmt.Println("이제 GitHub Desktop 에서 Commit → Push 하면 플레이어에게 배포됩니다.")
	}
	if !hasFlag("--no-pause") {
		fmt.Print("\nEnter 를 누르면 닫힙니다...")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
	os.Exit(code)
}

func hasFlag(f string) bool {
	for _, a := range os.Args[1:] {
		if a == f {
			return true
		}
	}
	return false
}

// packRoot is the folder given as an argument, else the folder holding the
// exe (double-click), else the current folder.
func packRoot() string {
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "--") {
			return a
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, "pack.json")); err == nil {
			return dir
		}
	}
	wd, _ := os.Getwd()
	return wd
}
