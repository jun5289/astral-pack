package patch

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// ProfileSpec describes the launcher profile ("설치 설정") we add.
type ProfileSpec struct {
	Key       string // key inside "profiles", e.g. "astral-class"
	Name      string // shown in the launcher
	VersionID string
	GameDir   string
	JavaArgs  string // only applied when the player has not set their own
	Icon      string
}

// Profile files the official launcher reads. The Microsoft Store / Xbox app
// build uses the second one.
var profileFiles = []string{"launcher_profiles.json", "launcher_profiles_microsoft_store.json"}

// WriteLauncherProfile adds or updates our profile in every launcher profile
// file that exists (creating launcher_profiles.json if none does). Every other
// profile and setting is preserved, and a .bak copy is kept before writing.
// lastUsed is set to now so the launcher pre-selects ASTRAL.
func WriteLauncherProfile(mcDir string, spec ProfileSpec, now time.Time) ([]string, error) {
	var written []string
	for i, name := range profileFiles {
		path := filepath.Join(mcDir, name)
		raw, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			if i != 0 {
				continue
			}
			raw = nil
		} else if err != nil {
			return written, fmt.Errorf("%s 읽기 실패: %w", name, err)
		}
		updated, err := mergeProfile(raw, spec, now)
		if err != nil {
			return written, fmt.Errorf("%s: %w", name, err)
		}
		if err := os.MkdirAll(mcDir, 0o755); err != nil {
			return written, err
		}
		if raw != nil {
			if err := os.WriteFile(path+".bak", raw, 0o644); err != nil {
				return written, fmt.Errorf("%s 백업 실패: %w", name, err)
			}
		}
		if err := writeFileAtomic(path, updated); err != nil {
			return written, fmt.Errorf("%s 저장 실패 (런처를 닫고 다시 시도): %w", name, err)
		}
		written = append(written, path)
	}
	return written, nil
}

func mergeProfile(raw []byte, spec ProfileSpec, now time.Time) ([]byte, error) {
	root := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &root); err != nil {
			return nil, fmt.Errorf("런처 설정 파일이 손상되어 수정하지 않았습니다: %w", err)
		}
	}
	profiles, _ := root["profiles"].(map[string]any)
	if profiles == nil {
		profiles = map[string]any{}
	}
	ts := now.UTC().Format("2006-01-02T15:04:05.000Z")
	p, _ := profiles[spec.Key].(map[string]any)
	if p == nil {
		p = map[string]any{"created": ts, "type": "custom"}
		if spec.Icon != "" {
			p["icon"] = spec.Icon
		}
	}
	p["name"] = spec.Name
	p["lastVersionId"] = spec.VersionID
	p["gameDir"] = spec.GameDir
	p["lastUsed"] = ts
	if _, has := p["javaArgs"]; !has && spec.JavaArgs != "" {
		p["javaArgs"] = spec.JavaArgs
	}
	profiles[spec.Key] = p
	root["profiles"] = profiles
	if _, ok := root["settings"]; !ok {
		root["settings"] = map[string]any{}
	}
	if _, ok := root["version"]; !ok {
		root["version"] = 3
	}
	return json.MarshalIndent(root, "", "  ")
}
