// Package packtool builds manifest.json from a pack folder for the operator.
package packtool

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"astral-patcher/internal/patch"
)

// External is a file downloaded from its original site (e.g. Modrinth) rather
// than re-uploaded, which keeps third-party mod licences intact.
type External struct {
	Path   string `json:"path"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256,omitempty"`
}

// PackConfig is pack.json, edited by the operator.
type PackConfig struct {
	PackName        string              `json:"packName"`
	PackVersion     string              `json:"packVersion"`
	Minecraft       string              `json:"minecraft"`
	FabricLoader    string              `json:"fabricLoader"`
	Notice          string              `json:"notice"`
	JavaArgs        string              `json:"javaArgs,omitempty"`
	JavaModules     []string            `json:"javaModules,omitempty"`
	Server          *patch.ServerInfo   `json:"server,omitempty"`
	BaseURL         string              `json:"baseUrl"`
	ManagedDirs     []string            `json:"managedDirs"`
	ClientOnlyFiles []string            `json:"clientOnlyFiles,omitempty"`
	KeepPlayerEdits []string            `json:"keepPlayerEdits"`
	External        []External          `json:"external"`
	ImportMods      *ImportMods         `json:"importMods,omitempty"`
	Launcher        *patch.LauncherInfo `json:"launcher,omitempty"`
}

// Report lists what Build did, for the operator.
type Report struct {
	Warnings     []string
	FromModrinth []string // linked to Modrinth's CDN
	AutoUploaded []string // copied to auto/mods, must be pushed to GitHub
	Excluded     []string
	ClientOnly   []string // not installed on the server
}

// GitHubRawLimit is GitHub's hard per-file limit.
const GitHubRawLimit = 100 << 20

// Build reads <root>/pack.json, <root>/notice.txt (optional) and every file in
// <root>/files, and returns a validated manifest plus warnings.
func Build(ctx context.Context, root string, client *http.Client, log func(string)) (*patch.Manifest, *Report, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if log == nil {
		log = func(string) {}
	}
	raw, err := os.ReadFile(filepath.Join(root, "pack.json"))
	if err != nil {
		return nil, nil, fmt.Errorf("pack.json 을 읽을 수 없습니다: %w", err)
	}
	var pc PackConfig
	if err := json.Unmarshal(raw, &pc); err != nil {
		return nil, nil, fmt.Errorf("pack.json 형식 오류: %w", err)
	}
	if strings.Contains(pc.BaseURL, "YOUR_GITHUB_ID") || pc.BaseURL == "" {
		return nil, nil, errors.New("pack.json 의 baseUrl 을 실제 GitHub 주소로 바꿔주세요")
	}
	if !strings.HasSuffix(pc.BaseURL, "/") {
		pc.BaseURL += "/"
	}
	if b, err := os.ReadFile(filepath.Join(root, "notice.txt")); err == nil {
		pc.Notice = strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n"))
	}

	m := &patch.Manifest{
		PackName: pc.PackName, PackVersion: pc.PackVersion, Minecraft: pc.Minecraft,
		FabricLoader: pc.FabricLoader, Notice: pc.Notice, JavaArgs: pc.JavaArgs, JavaModules: pc.JavaModules,
		Server: pc.Server, ManagedDirs: pc.ManagedDirs, Launcher: pc.Launcher,
	}
	rep := &Report{}

	filesDir := filepath.Join(root, "files")
	err = filepath.WalkDir(filesDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p == filesDir {
				return nil
			}
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		rel, _ := filepath.Rel(filesDir, p)
		rel = filepath.ToSlash(rel)
		sum, size, err := hashFile(p)
		if err != nil {
			return err
		}
		if size >= GitHubRawLimit {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s 가 100MB 이상이라 GitHub에 올릴 수 없습니다", rel))
		}
		entry := patch.FileEntry{Path: rel, URL: pc.BaseURL + escapePath(rel), SHA256: sum, Size: size}
		if slices.Contains(pc.ClientOnlyFiles, rel) {
			entry.Side = "client"
			rep.ClientOnly = append(rep.ClientOnly, rel)
		}
		m.Files = append(m.Files, entry)
		log("  [업로드] " + rel)
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("files 폴더 읽기 실패: %w", err)
	}

	for _, e := range pc.External {
		sum := strings.ToLower(e.SHA256)
		var size int64
		log("  [외부] " + e.Path + " 확인 중...")
		s, n, err := hashURL(ctx, client, e.URL)
		if err != nil {
			return nil, nil, fmt.Errorf("%s (%s): %w", e.Path, e.URL, err)
		}
		if sum != "" && sum != s {
			return nil, nil, fmt.Errorf("%s: 적어둔 sha256 과 실제 파일이 다릅니다", e.Path)
		}
		sum, size = s, n
		m.Files = append(m.Files, patch.FileEntry{Path: e.Path, URL: e.URL, SHA256: sum, Size: size})
	}

	if pc.ImportMods != nil && pc.ImportMods.From != "" {
		if !strings.HasSuffix(pc.BaseURL, "/files/") {
			return nil, nil, errors.New("importMods 를 쓰려면 baseUrl 이 .../files/ 로 끝나야 합니다")
		}
		autoBase := strings.TrimSuffix(pc.BaseURL, "files/") + AutoDir + "/"
		imported, err := importMods(ctx, client, root, autoBase, pc.ImportMods, rep, log)
		if err != nil {
			return nil, nil, err
		}
		for _, e := range imported {
			m.Files = append(m.Files, patch.FileEntry{Path: e.Path, URL: e.URL, SHA256: e.SHA256, Size: e.Size, Side: e.Side})
			if e.Side == "client" {
				rep.ClientOnly = append(rep.ClientOnly, strings.TrimPrefix(e.Path, "mods/"))
			}
		}
	}
	m.SideInfo = true

	no := false
	for i := range m.Files {
		for _, prefix := range pc.KeepPlayerEdits {
			if strings.HasPrefix(strings.ToLower(m.Files[i].Path), strings.ToLower(prefix)) {
				m.Files[i].Overwrite = &no
			}
		}
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path })

	if err := m.Validate(); err != nil {
		return nil, rep, err
	}
	managed := false
	for _, f := range m.Files {
		for _, d := range m.ManagedDirs {
			if strings.HasPrefix(f.Path, d+"/") {
				managed = true
			}
		}
	}
	if len(m.ManagedDirs) > 0 && !managed {
		rep.Warnings = append(rep.Warnings, "managedDirs 폴더에 파일이 하나도 없습니다. 이대로 올리면 플레이어의 해당 폴더 파일이 전부 백업 폴더로 옮겨집니다")
	}
	return m, rep, nil
}

func escapePath(rel string) string {
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func hashFile(p string) (string, int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, err
}

func hashURL(ctx context.Context, client *http.Client, u string) (string, int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	h := sha256.New()
	n, err := io.Copy(h, resp.Body)
	return hex.EncodeToString(h.Sum(nil)), n, err
}

// Write saves manifest.json in root.
func Write(root string, m *patch.Manifest) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "manifest.json"), append(b, '\n'), 0o644)
}
