// ASTRAL Launcher: updates the pack from GitHub, then starts the official
// Minecraft Launcher on a profile that joins the server automatically.
package main

import (
	_ "embed"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"astral-patcher/internal/patch"
)

//go:embed default-config.json
var defaultConfig []byte

//go:embed index.html
var indexHTML string

func main() {
	logFile := openLog()
	if logFile != nil {
		defer logFile.Close()
		log.SetOutput(logFile)
	}
	log.Printf("ASTRAL Launcher %s 시작", patch.LauncherVersion)

	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	cfg, cfgErr := patch.LoadConfig(defaultConfig, exeDir)
	if cfgErr != nil {
		log.Printf("설정 오류: %v", cfgErr)
	}
	if err := runUI(cfg, cfgErr); err != nil {
		log.Printf("종료 오류: %v", err)
		fatal(err)
	}
}

// openLog writes to %LOCALAPPDATA%\AstralLauncher\launcher.log (or the temp
// folder) so players can send it when something goes wrong.
func openLog() io.WriteCloser {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "AstralLauncher")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil
	}
	p := filepath.Join(dir, "launcher.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
		os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	fmt.Fprintf(f, "\n===== %s =====\n", time.Now().Format(time.RFC3339))
	return f
}

func logDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "AstralLauncher")
}
