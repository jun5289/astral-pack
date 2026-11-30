package patch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultFabricMeta is the official Fabric metadata service.
const DefaultFabricMeta = "https://meta.fabricmc.net"

// VersionID is the launcher version this pack plays on. It is ours alone, so
// adding the auto-join argument never touches a player's other Fabric
// installs.
func VersionID(profileKey, mc, loader string) string {
	return fmt.Sprintf("%s-%s-fabric-%s", profileKey, mc, loader)
}

// InstallVersion fetches the Fabric launcher profile for mc/loader and writes
// it under .minecraft/versions as our own version, adding a Quick Play game
// argument so the game connects straight to the server. Existing content is
// rewritten only when it differs (e.g. the server address changed).
func InstallVersion(ctx context.Context, client *http.Client, metaBase, mcDir, profileKey string, m *Manifest) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if metaBase == "" {
		metaBase = DefaultFabricMeta
	}
	id := VersionID(profileKey, m.Minecraft, m.FabricLoader)
	u := fmt.Sprintf("%s/v2/versions/loader/%s/%s/profile/json", metaBase,
		url.PathEscape(m.Minecraft), url.PathEscape(m.FabricLoader))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Fabric 정보를 받을 수 없습니다 (인터넷 연결 확인): %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Fabric %s / 마인크래프트 %s 조합을 찾을 수 없습니다 (HTTP %d)", m.FabricLoader, m.Minecraft, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}

	var profile map[string]any
	if err := json.Unmarshal(raw, &profile); err != nil {
		return "", fmt.Errorf("Fabric 정보 형식 오류: %w", err)
	}
	if profile["inheritsFrom"] != m.Minecraft {
		return "", fmt.Errorf("Fabric 정보가 마인크래프트 %s 용이 아닙니다", m.Minecraft)
	}
	profile["id"] = id

	args, _ := profile["arguments"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}
	game, _ := args["game"].([]any)
	if m.Server != nil && m.Server.Address != "" && !m.Server.ManualConnect {
		host, port, err := SplitServerAddress(m.Server.Address)
		if err != nil {
			return "", err
		}
		game = append(game, "--quickPlayMultiplayer", host+":"+strconv.Itoa(port))
	}
	if game == nil {
		game = []any{}
	}
	args["game"] = game
	if len(m.JavaModules) > 0 {
		jvm, _ := args["jvm"].([]any)
		args["jvm"] = append(jvm, "--add-modules="+strings.Join(m.JavaModules, ","))
	}
	profile["arguments"] = args

	out, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return "", err
	}
	dir := filepath.Join(mcDir, "versions", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("마인크래프트 폴더에 쓸 수 없습니다: %w", err)
	}
	jsonPath := filepath.Join(dir, id+".json")
	if old, err := os.ReadFile(jsonPath); err != nil || !bytes.Equal(old, out) {
		if err := writeFileAtomic(jsonPath, out); err != nil {
			return "", err
		}
	}
	// The official installer leaves an empty jar next to the json; some
	// launcher versions expect it.
	jarPath := filepath.Join(dir, id+".jar")
	if _, err := os.Stat(jarPath); err != nil {
		if err := os.WriteFile(jarPath, nil, 0o644); err != nil {
			return "", err
		}
	}
	return id, nil
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
