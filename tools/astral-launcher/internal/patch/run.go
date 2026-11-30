package patch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Config is the launcher's own settings: the embedded default, optionally
// overridden by launcher.json next to the exe.
type Config struct {
	ManifestURL string `json:"manifestUrl"`
	Title       string `json:"title"`
	ProfileKey  string `json:"profileKey"`
	GameFolder  string `json:"gameFolder"` // folder name under %APPDATA%
	Icon        string `json:"icon"`
	// Optional overrides.
	MinecraftDir string `json:"minecraftDir,omitempty"`
	GameDir      string `json:"gameDir,omitempty"`
	LauncherPath string `json:"launcherPath,omitempty"`
	FabricMeta   string `json:"fabricMeta,omitempty"`
}

// LauncherVersion is this build's version, compared with manifest.launcher.
var LauncherVersion = "1.1.0"

const placeholderMarker = "YOUR_GITHUB_ID"

var keyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,40}$`)

// LoadConfig merges launcher.json (if present in exeDir) over the defaults.
func LoadConfig(defaults []byte, exeDir string) (*Config, error) {
	var c Config
	if err := json.Unmarshal(defaults, &c); err != nil {
		return nil, fmt.Errorf("기본 설정 오류: %w", err)
	}
	if exeDir != "" {
		if raw, err := os.ReadFile(filepath.Join(exeDir, "launcher.json")); err == nil {
			if err := json.Unmarshal(raw, &c); err != nil {
				return nil, fmt.Errorf("launcher.json 형식 오류: %w", err)
			}
		}
	}
	if c.ManifestURL == "" || strings.Contains(c.ManifestURL, placeholderMarker) {
		return nil, errors.New("launcher.json 의 manifestUrl 을 실제 GitHub 주소로 바꿔주세요")
	}
	if !strings.HasPrefix(c.ManifestURL, "https://") && !strings.HasPrefix(c.ManifestURL, "http://") {
		return nil, errors.New("manifestUrl 은 http(s) 주소여야 합니다")
	}
	if !keyRe.MatchString(c.ProfileKey) {
		return nil, fmt.Errorf("profileKey 는 영문 소문자/숫자/- 만 쓸 수 있습니다: %q", c.ProfileKey)
	}
	if _, err := CleanRelPath(c.GameFolder); err != nil || strings.Contains(c.GameFolder, "/") {
		return nil, fmt.Errorf("gameFolder 이름이 올바르지 않습니다: %q", c.GameFolder)
	}
	if c.Title == "" {
		c.Title = "ASTRAL CLASS"
	}
	return &c, nil
}

// Paths resolves the .minecraft folder and the pack's game folder.
func (c *Config) Paths() (mcDir, gameDir string, err error) {
	base := os.Getenv("APPDATA")
	if runtime.GOOS != "windows" || base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", "", err
		}
		base = home
	}
	mcDir = c.MinecraftDir
	if mcDir == "" {
		mcDir = filepath.Join(base, ".minecraft")
	}
	if c.GameDir != "" {
		if !filepath.IsAbs(c.GameDir) {
			return "", "", errors.New("gameDir에는 전체 경로를 입력해야 합니다")
		}
		return mcDir, c.GameDir, nil
	}
	return mcDir, filepath.Join(base, c.GameFolder), nil
}

// SaveGameDir updates the local override while retaining the other settings.
func SaveGameDir(exeDir, gameDir string) error {
	if !filepath.IsAbs(gameDir) {
		return errors.New("게임 폴더에는 전체 경로를 입력해야 합니다")
	}
	path := filepath.Join(exeDir, "launcher.json")
	settings := map[string]json.RawMessage{}
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &settings); err != nil {
			return err
		}
		if settings == nil {
			return errors.New("launcher.json 설정이 비어 있습니다")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	settings["gameDir"], _ = json.Marshal(gameDir)
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}

// FetchManifest downloads and validates the manifest. A cache-busting query
// avoids GitHub's few-minute CDN cache right after an upload.
func FetchManifest(ctx context.Context, client *http.Client, manifestURL string, now time.Time) (*Manifest, error) {
	if client == nil {
		client = http.DefaultClient
	}
	sep := "?"
	if strings.Contains(manifestURL, "?") {
		sep = "&"
	}
	u := fmt.Sprintf("%s%st=%d", manifestURL, sep, now.Unix())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("업데이트 서버에 연결할 수 없습니다 (인터넷 연결 확인): %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("업데이트 목록을 받을 수 없습니다: HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	return ParseManifest(raw)
}

// Outcome is what the UI needs after a successful update.
type Outcome struct {
	Manifest  *Manifest
	Sync      *SyncResult
	VersionID string
	GameDir   string
	MCDir     string
	NewerApp  bool
}

// Update runs the whole patch: manifest → files → Fabric version → profile.
func Update(ctx context.Context, c *Config, client *http.Client, report Reporter) (*Outcome, error) {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Minute}
	}
	mcDir, gameDir, err := c.Paths()
	if err != nil {
		return nil, err
	}
	report.emit(Event{Type: "status", Message: "업데이트 정보를 확인하는 중..."})
	m, err := FetchManifest(ctx, client, c.ManifestURL, time.Now())
	if err != nil {
		return nil, err
	}
	report.emit(Event{Type: "notice", Message: m.Notice})

	s := &Syncer{Client: client, InstanceDir: gameDir, Report: report, Side: "client"}
	res, err := s.Sync(ctx, m)
	if err != nil {
		return nil, err
	}

	report.emit(Event{Type: "status", Message: "Fabric " + m.FabricLoader + " 준비 중..."})
	id, err := InstallVersion(ctx, client, c.FabricMeta, mcDir, c.ProfileKey, m)
	if err != nil {
		return nil, err
	}

	name := c.Title
	if m.PackName != "" {
		name = m.PackName
	}
	if _, err := WriteLauncherProfile(mcDir, ProfileSpec{
		Key: c.ProfileKey, Name: name, VersionID: id, GameDir: gameDir,
		JavaArgs: m.JavaArgs, Icon: c.Icon,
	}, time.Now()); err != nil {
		return nil, err
	}

	out := &Outcome{Manifest: m, Sync: res, VersionID: id, GameDir: gameDir, MCDir: mcDir}
	if m.Launcher != nil && CompareVersions(m.Launcher.Version, LauncherVersion) > 0 {
		out.NewerApp = true
	}
	return out, nil
}

// CompareVersions compares dotted numeric versions ("1.2.10" > "1.2.9").
func CompareVersions(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			fmt.Sscanf(pa[i], "%d", &x)
		}
		if i < len(pb) {
			fmt.Sscanf(pb[i], "%d", &y)
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

// LauncherCandidates lists where the official Minecraft Launcher is usually
// installed on Windows, in order of preference.
func LauncherCandidates(getenv func(string) string) []string {
	var out []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if base := getenv(env); base != "" {
			out = append(out, filepath.Join(base, "Minecraft Launcher", "MinecraftLauncher.exe"))
		}
	}
	if base := getenv("LOCALAPPDATA"); base != "" {
		out = append(out, filepath.Join(base, "Programs", "Minecraft Launcher", "MinecraftLauncher.exe"))
	}
	return out
}
