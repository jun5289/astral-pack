// Package patch contains the platform-independent core of the ASTRAL launcher:
// manifest parsing, file synchronisation, Fabric installation and launcher
// profile management.
package patch

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
)

// FileEntry is one file the launcher keeps in sync inside the game folder.
type FileEntry struct {
	// Path is relative to the game folder and always uses forward slashes,
	// e.g. "mods/astral-class-0.17.9.jar".
	Path   string `json:"path"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	// Overwrite=false means "only install when missing" (used for config
	// files the player may edit). Omitted means true.
	Overwrite *bool `json:"overwrite,omitempty"`
	// Side limits where the file is installed: "client", "server" or ""
	// (both). Client-only mods such as shaders must never reach a server.
	Side string `json:"side,omitempty"`
}

// ForSide reports whether the file belongs on the given side.
func (f FileEntry) ForSide(side string) bool { return f.Side == "" || side == "" || f.Side == side }

// AlwaysOverwrite reports whether a differing local copy is replaced.
func (f FileEntry) AlwaysOverwrite() bool { return f.Overwrite == nil || *f.Overwrite }

// ServerInfo identifies the server in the launcher.
type ServerInfo struct {
	Name          string `json:"name"`
	Address       string `json:"address"` // host or host:port
	ManualConnect bool   `json:"manualConnect,omitempty"`
}

// LauncherInfo advertises the newest launcher build so old copies can tell
// players to download a new one.
type LauncherInfo struct {
	Version     string `json:"version"`
	DownloadURL string `json:"downloadUrl"`
}

// Manifest is the update list published on GitHub.
type Manifest struct {
	PackName     string        `json:"packName"`
	PackVersion  string        `json:"packVersion"`
	Minecraft    string        `json:"minecraft"`
	FabricLoader string        `json:"fabricLoader"`
	Notice       string        `json:"notice"`
	JavaArgs     string        `json:"javaArgs,omitempty"`
	JavaModules  []string      `json:"javaModules,omitempty"`
	Server       *ServerInfo   `json:"server,omitempty"`
	ManagedDirs  []string      `json:"managedDirs"`
	Files        []FileEntry   `json:"files"`
	Launcher     *LauncherInfo `json:"launcher,omitempty"`
	// SideInfo is true when packtool classified client-only files, which
	// the server updater requires.
	SideInfo bool `json:"sideInfo,omitempty"`
}

var (
	versionRe = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$`)
	sha256Re  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	hostRe    = regexp.MustCompile(`^[0-9A-Za-z.-]{1,253}$`)
	moduleRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)*$`)
)

// Folders inside the game directory the launcher must never manage, because
// they hold the player's own data.
var protectedRoots = map[string]bool{
	"saves": true, "screenshots": true, "logs": true, "crash-reports": true,
	"resourcepacks": true, "shaderpacks": true, "options.txt": true,
	"servers.dat": true, ".launcher-backup": true,
}

// ParseManifest decodes and validates a manifest.
func ParseManifest(data []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("업데이트 목록(manifest.json) 형식 오류: %w", err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

// Validate rejects anything that could write outside the game folder or
// touch the player's own data.
func (m *Manifest) Validate() error {
	if !versionRe.MatchString(m.Minecraft) {
		return fmt.Errorf("manifest: minecraft 버전이 올바르지 않습니다: %q", m.Minecraft)
	}
	if !versionRe.MatchString(m.FabricLoader) {
		return fmt.Errorf("manifest: fabricLoader 버전이 올바르지 않습니다: %q", m.FabricLoader)
	}
	if m.Server != nil && m.Server.Address != "" {
		if _, _, err := SplitServerAddress(m.Server.Address); err != nil {
			return err
		}
	}
	if strings.ContainsAny(m.JavaArgs, "\r\n") {
		return errors.New("manifest: javaArgs에 줄바꿈을 넣을 수 없습니다")
	}
	for _, module := range m.JavaModules {
		if !moduleRe.MatchString(module) {
			return fmt.Errorf("manifest: Java 모듈 이름이 올바르지 않습니다: %q", module)
		}
	}
	for _, d := range m.ManagedDirs {
		clean, err := CleanRelPath(d)
		if err != nil {
			return fmt.Errorf("manifest: managedDirs %q: %w", d, err)
		}
		if protectedRoots[strings.ToLower(strings.Split(clean, "/")[0])] {
			return fmt.Errorf("manifest: managedDirs에 플레이어 데이터 폴더 %q 를 넣을 수 없습니다", d)
		}
	}
	seen := map[string]bool{}
	for i, f := range m.Files {
		clean, err := CleanRelPath(f.Path)
		if err != nil {
			return fmt.Errorf("manifest: files[%d] 경로 %q: %w", i, f.Path, err)
		}
		if protectedRoots[strings.ToLower(strings.Split(clean, "/")[0])] {
			return fmt.Errorf("manifest: files[%d] 는 플레이어 데이터 %q 를 덮어쓸 수 없습니다", i, f.Path)
		}
		key := strings.ToLower(clean)
		if seen[key] {
			return fmt.Errorf("manifest: 같은 파일이 두 번 들어있습니다: %s", f.Path)
		}
		seen[key] = true
		if !sha256Re.MatchString(f.SHA256) {
			return fmt.Errorf("manifest: %s 의 sha256 값이 올바르지 않습니다", f.Path)
		}
		if !strings.HasPrefix(f.URL, "https://") && !strings.HasPrefix(f.URL, "http://") {
			return fmt.Errorf("manifest: %s 의 url은 http(s) 주소여야 합니다", f.Path)
		}
		if f.Side != "" && f.Side != "client" && f.Side != "server" {
			return fmt.Errorf("manifest: %s 의 side 값이 올바르지 않습니다: %q", f.Path, f.Side)
		}
		if f.Size < 0 {
			return fmt.Errorf("manifest: %s 의 size가 음수입니다", f.Path)
		}
	}
	return nil
}

// CleanRelPath normalises a manifest path and rejects absolute paths,
// drive letters, backslashes and any "." / ".." segment.
func CleanRelPath(p string) (string, error) {
	if p == "" {
		return "", errors.New("빈 경로")
	}
	if strings.ContainsAny(p, "\\:\x00") || strings.HasPrefix(p, "/") {
		return "", errors.New("허용되지 않는 경로 형식")
	}
	parts := strings.Split(p, "/")
	for _, s := range parts {
		if s == "" || s == "." || s == ".." {
			return "", errors.New("허용되지 않는 경로 구성요소")
		}
		if strings.HasSuffix(s, " ") || strings.HasSuffix(s, ".") {
			return "", errors.New("Windows에서 쓸 수 없는 파일 이름")
		}
	}
	return p, nil
}

// SplitServerAddress validates "host" or "host:port".
func SplitServerAddress(addr string) (host string, port int, err error) {
	host, port = addr, 25565
	if h, p, e := net.SplitHostPort(addr); e == nil {
		n, convErr := strconv.Atoi(p)
		if convErr != nil || n < 1 || n > 65535 {
			return "", 0, fmt.Errorf("manifest: 서버 포트가 올바르지 않습니다: %q", addr)
		}
		host, port = h, n
	}
	if !hostRe.MatchString(host) {
		return "", 0, fmt.Errorf("manifest: 서버 주소가 올바르지 않습니다: %q", addr)
	}
	return host, port, nil
}
