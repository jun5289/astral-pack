// astral-server-updater: run by start.bat / start.sh before the server starts.
// Brings mods/ in line with the pack (server-side mods only), keeps
// extra-mods/, and prepares fabric-server-launch.jar. Never touches the world.
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"astral-patcher/internal/patch"
	"astral-patcher/internal/server"
)

func main() {
	dir := serverDir()
	fmt.Println("ASTRAL 서버 업데이트 —", dir)
	cfg, err := server.LoadConfig(dir)
	if err != nil {
		fail(err)
	}
	last := ""
	res, err := server.Update(context.Background(), dir, cfg, nil, func(e patch.Event) {
		switch e.Type {
		case "progress":
			if e.Message != last {
				last = e.Message
				fmt.Printf("  %s (%d/%d)\n", e.Message, e.FileIndex, e.FileCount)
			}
		case "status":
			if !strings.HasPrefix(e.Message, "파일 확인 중") {
				fmt.Println(e.Message)
			}
		}
	})
	if err != nil {
		fail(err)
	}
	fmt.Printf("완료: 팩 %s, 새로 받은 파일 %d개", res.Manifest.PackVersion, len(res.Sync.Downloaded))
	if len(res.Extras) > 0 {
		fmt.Printf(", extra-mods %d개 유지", len(res.Extras))
	}
	fmt.Println()
	if len(res.Sync.MovedAway) > 0 {
		fmt.Printf("목록에 없는/클라이언트 전용 파일 %d개를 %s 로 옮겼습니다:\n", len(res.Sync.MovedAway), res.Sync.BackupDir)
		for _, p := range res.Sync.MovedAway {
			fmt.Println("   -", p)
		}
	}

	if !server.EULAAccepted(dir) {
		fmt.Println("\n마인크래프트 서버를 실행하려면 EULA(https://aka.ms/MinecraftEULA)에 동의해야 합니다.")
		fmt.Print("동의하십니까? (y 입력 후 Enter): ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.ToLower(strings.TrimSpace(line)) != "y" {
			fail(fmt.Errorf("EULA 에 동의하지 않아 서버를 시작하지 않습니다"))
		}
		if err := server.AcceptEULA(dir, time.Now()); err != nil {
			fail(err)
		}
	}
}

func serverDir() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Dir(exe)
	}
	wd, _ := os.Getwd()
	return wd
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "\n[실패]", err)
	os.Exit(1)
}
