package packtool

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ImportMods copies the mod list from an existing game instance (e.g. a
// CurseForge profile's mods folder).
type ImportMods struct {
	From string `json:"from"`
	// Exclude skips jars whose file name starts with any of these
	// (case-insensitive), e.g. "astral-class-" when the latest build is put
	// in files/mods by hand.
	Exclude []string `json:"exclude"`
	// ModrinthLookup links jars Modrinth knows to Modrinth's CDN instead of
	// re-uploading them. Default true.
	ModrinthLookup *bool `json:"modrinthLookup,omitempty"`
	// ClientOnly marks jars (by file-name prefix) that must not be installed
	// on the server, for mods Modrinth does not know.
	ClientOnly []string `json:"clientOnly"`
}

// ModrinthAPI is overridable in tests.
var ModrinthAPI = "https://api.modrinth.com"

// AutoDir is the tool-owned folder (wiped and refilled every run) holding
// imported jars that must be uploaded to GitHub.
const AutoDir = "auto"

type localJar struct {
	name, path, sha1, sha256 string
	size                     int64
}

// importMods returns manifest entries for every jar in im.From. Jars unknown
// to Modrinth are copied into <root>/auto/mods and served from autoBase.
func importMods(ctx context.Context, client *http.Client, root, autoBase string, im *ImportMods, rep *Report, log func(string)) ([]FileEntryOut, error) {
	entries, err := os.ReadDir(im.From)
	if err != nil {
		return nil, fmt.Errorf("importMods.from 폴더를 읽을 수 없습니다 (%s): %w", im.From, err)
	}
	var jars []localJar
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".jar") {
			continue
		}
		if hasPrefixFold(name, im.Exclude) {
			log("  [제외] " + name)
			rep.Excluded = append(rep.Excluded, name)
			continue
		}
		p := filepath.Join(im.From, name)
		s1, s256, size, err := hashBoth(p)
		if err != nil {
			return nil, fmt.Errorf("%s 읽기 실패: %w", name, err)
		}
		jars = append(jars, localJar{name, p, s1, s256, size})
	}

	known := map[string]modrinthFile{}
	if im.ModrinthLookup == nil || *im.ModrinthLookup {
		log(fmt.Sprintf("  Modrinth 에서 %d개 모드 확인 중...", len(jars)))
		known, err = modrinthLookup(ctx, client, jars)
		if err != nil {
			return nil, fmt.Errorf("Modrinth 조회 실패 (인터넷 연결 확인, 또는 pack.json 에서 modrinthLookup 을 false 로): %w", err)
		}
	}

	autoMods := filepath.Join(root, AutoDir, "mods")
	if err := os.RemoveAll(filepath.Join(root, AutoDir)); err != nil {
		return nil, fmt.Errorf("auto 폴더 정리 실패: %w", err)
	}
	var out []FileEntryOut
	for _, j := range jars {
		rel := "mods/" + j.name
		side := ""
		if hasPrefixFold(j.name, im.ClientOnly) {
			side = "client"
		}
		if mf, ok := known[j.sha1]; ok {
			if mf.clientOnly {
				side = "client"
			}
			out = append(out, FileEntryOut{Path: rel, URL: mf.url, SHA256: j.sha256, Size: j.size, Side: side})
			rep.FromModrinth = append(rep.FromModrinth, j.name)
			continue
		}
		if err := os.MkdirAll(autoMods, 0o755); err != nil {
			return nil, err
		}
		if err := copyFile(j.path, filepath.Join(autoMods, j.name)); err != nil {
			return nil, fmt.Errorf("%s 복사 실패: %w", j.name, err)
		}
		out = append(out, FileEntryOut{Path: rel, URL: autoBase + escapePath(rel), SHA256: j.sha256, Size: j.size, Side: side})
		rep.AutoUploaded = append(rep.AutoUploaded, j.name)
		if j.size >= GitHubRawLimit {
			rep.Warnings = append(rep.Warnings, j.name+" 가 100MB 이상이라 GitHub에 올릴 수 없습니다")
		}
	}
	sort.Strings(rep.FromModrinth)
	sort.Strings(rep.AutoUploaded)
	return out, nil
}

// FileEntryOut mirrors patch.FileEntry without the overwrite flag.
type FileEntryOut struct {
	Path, URL, SHA256, Side string
	Size                    int64
}

type modrinthFile struct {
	url        string
	clientOnly bool
}

func modrinthLookup(ctx context.Context, client *http.Client, jars []localJar) (map[string]modrinthFile, error) {
	known := map[string]modrinthFile{}
	if len(jars) == 0 {
		return known, nil
	}
	hashes := make([]string, len(jars))
	for i, j := range jars {
		hashes[i] = j.sha1
	}
	body, _ := json.Marshal(map[string]any{"hashes": hashes, "algorithm": "sha1"})
	var versions map[string]struct {
		ProjectID string `json:"project_id"`
		Files     []struct {
			URL    string            `json:"url"`
			Hashes map[string]string `json:"hashes"`
		} `json:"files"`
	}
	if err := modrinthCall(ctx, client, http.MethodPost, "/v2/version_files", body, &versions); err != nil {
		return nil, err
	}
	projectOf := map[string]string{}
	var ids []string
	for h, v := range versions {
		for _, f := range v.Files {
			if strings.EqualFold(f.Hashes["sha1"], h) && strings.HasPrefix(f.URL, "https://") {
				known[strings.ToLower(h)] = modrinthFile{url: f.URL}
				if v.ProjectID != "" {
					projectOf[strings.ToLower(h)] = v.ProjectID
					ids = append(ids, v.ProjectID)
				}
			}
		}
	}
	if len(ids) == 0 {
		return known, nil
	}
	idsJSON, _ := json.Marshal(ids)
	var projects []struct {
		ID         string `json:"id"`
		ServerSide string `json:"server_side"`
	}
	if err := modrinthCall(ctx, client, http.MethodGet, "/v2/projects?ids="+url.QueryEscape(string(idsJSON)), nil, &projects); err != nil {
		return nil, fmt.Errorf("모드 정보(클라이언트/서버 구분) 조회 실패: %w", err)
	}
	clientOnly := map[string]bool{}
	for _, p := range projects {
		if p.ServerSide == "unsupported" {
			clientOnly[p.ID] = true
		}
	}
	for h, pid := range projectOf {
		if clientOnly[pid] {
			mf := known[h]
			mf.clientOnly = true
			known[h] = mf
		}
	}
	return known, nil
}

func modrinthCall(ctx context.Context, client *http.Client, method, path string, body []byte, out any) error {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, ModrinthAPI+path, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "astral-packtool/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(out)
}

func hashBoth(p string) (string, string, int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", "", 0, err
	}
	defer f.Close()
	h1, h256 := sha1.New(), sha256.New()
	n, err := io.Copy(io.MultiWriter(h1, h256), f)
	return hex.EncodeToString(h1.Sum(nil)), hex.EncodeToString(h256.Sum(nil)), n, err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func hasPrefixFold(name string, prefixes []string) bool {
	for _, p := range prefixes {
		if p != "" && strings.HasPrefix(strings.ToLower(name), strings.ToLower(p)) {
			return true
		}
	}
	return false
}
