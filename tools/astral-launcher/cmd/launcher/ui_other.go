//go:build !windows

package main

import (
	"context"
	"fmt"
	"os"

	"astral-patcher/internal/patch"
)

// runUI on non-Windows systems runs the update in the terminal. It exists so
// the update flow can be exercised during development.
func runUI(cfg *patch.Config, cfgErr error) error {
	if cfgErr != nil {
		return cfgErr
	}
	out, err := patch.Update(context.Background(), cfg, nil, func(e patch.Event) {
		if e.Type != "progress" {
			fmt.Printf("[%s] %s\n", e.Type, e.Message)
		}
	})
	if err != nil {
		return err
	}
	fmt.Printf("완료: %s, 버전 %s, 게임 폴더 %s\n", out.Manifest.PackVersion, out.VersionID, out.GameDir)
	return nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "오류:", err)
	os.Exit(1)
}
