package packtool

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"astral-patcher/internal/patch"
)

func TestBuildManifest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("boss mod")) }))
	defer srv.Close()

	root := t.TempDir()
	write(t, filepath.Join(root, "pack.json"), `{
	  "packName":"ASTRAL CLASS","packVersion":"0.17.9","minecraft":"1.21.1","fabricLoader":"0.16.10",
	  "server":{"name":"ASTRAL","address":"play.example.com"},
	  "baseUrl":"https://raw.githubusercontent.com/me/astral-pack/main/files",
	  "managedDirs":["mods"],"keepPlayerEdits":["config/"],
	  "clientOnlyFiles":["mods/astral class.jar"],
	  "external":[{"path":"mods/boss mod.jar","url":"`+srv.URL+`/boss.jar"}]}`)
	write(t, filepath.Join(root, "notice.txt"), "0.17.9 패치\r\n- 헤르메스 너프\r\n")
	write(t, filepath.Join(root, "files/mods/astral class.jar"), "jar")
	write(t, filepath.Join(root, "files/config/astral.json"), "{}")

	m, rep, err := Build(context.Background(), root, srv.Client(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Warnings) != 0 {
		t.Fatalf("unexpected warnings %v", rep.Warnings)
	}
	if m.Notice != "0.17.9 패치\n- 헤르메스 너프" {
		t.Fatalf("notice %q", m.Notice)
	}
	byPath := map[string]patch.FileEntry{}
	for _, f := range m.Files {
		byPath[f.Path] = f
	}
	jar := byPath["mods/astral class.jar"]
	if jar.URL != "https://raw.githubusercontent.com/me/astral-pack/main/files/mods/astral%20class.jar" || jar.Size != 3 {
		t.Fatalf("jar entry %+v", jar)
	}
	if jar.Side != "client" || len(rep.ClientOnly) != 1 {
		t.Fatalf("local client-only jar entry %+v, report %+v", jar, rep.ClientOnly)
	}
	if byPath["config/astral.json"].AlwaysOverwrite() {
		t.Fatal("config should keep player edits")
	}
	ext := byPath["mods/boss mod.jar"]
	if ext.URL != srv.URL+"/boss.jar" || ext.Size != 8 || len(ext.SHA256) != 64 {
		t.Fatalf("external entry %+v", ext)
	}
	if err := Write(root, m); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "manifest.json"))
	if _, err := patch.ParseManifest(b); err != nil {
		t.Fatalf("written manifest invalid: %v", err)
	}
}

func TestBuildRejectsPlaceholderAndWrongHash(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "pack.json"), `{"minecraft":"1.21.1","fabricLoader":"0.16.10","baseUrl":"https://raw.githubusercontent.com/YOUR_GITHUB_ID/x/main/files/"}`)
	if _, _, err := Build(context.Background(), root, nil, nil); err == nil || !strings.Contains(err.Error(), "baseUrl") {
		t.Fatalf("placeholder accepted: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("x")) }))
	defer srv.Close()
	write(t, filepath.Join(root, "pack.json"), `{"minecraft":"1.21.1","fabricLoader":"0.16.10","baseUrl":"https://h/f/",
	  "external":[{"path":"mods/a.jar","url":"`+srv.URL+`","sha256":"`+strings.Repeat("0", 64)+`"}]}`)
	if _, _, err := Build(context.Background(), root, srv.Client(), nil); err == nil {
		t.Fatal("wrong pinned sha accepted")
	}
}

func TestBuildWarnsWhenManagedDirEmpty(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "pack.json"), `{"minecraft":"1.21.1","fabricLoader":"0.16.10","baseUrl":"https://h/f/","managedDirs":["mods"]}`)
	_, rep, err := Build(context.Background(), root, nil, nil)
	if err != nil || len(rep.Warnings) != 1 {
		t.Fatalf("want 1 warning, got %v %v", rep, err)
	}
}

func write(t *testing.T, p, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestImportModsSplitsModrinthAndUpload(t *testing.T) {
	inst := t.TempDir()
	write(t, filepath.Join(inst, "fabric-api-0.116.14+1.21.1.jar"), "fabric api bytes")
	write(t, filepath.Join(inst, "ssteam-food-compat-0.9.0.jar"), "own mod")
	write(t, filepath.Join(inst, "astral-class-0.17.2.jar"), "old astral")
	write(t, filepath.Join(inst, "notes.txt"), "ignore me")
	write(t, filepath.Join(inst, "iris-fabric-1.8.jar"), "iris bytes")
	write(t, filepath.Join(inst, "main-menu-credits-1.2.0.jar"), "menu credits")

	known := sha1hex("fabric api bytes")
	iris := sha1hex("iris bytes")
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		if r.Method == http.MethodGet && r.URL.Path == "/v2/projects" {
			if !strings.Contains(r.URL.Query().Get("ids"), "YL57xq9U") {
				http.Error(w, "missing ids", 400)
				return
			}
			w.Write([]byte(`[{"id":"P7dR8mSH","client_side":"optional","server_side":"required"},
				{"id":"YL57xq9U","client_side":"required","server_side":"unsupported"}]`))
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/v2/version_files" {
			http.Error(w, "bad", 400)
			return
		}
		w.Write([]byte(`{"` + known + `":{"project_id":"P7dR8mSH","files":[{"url":"https://cdn.modrinth.com/data/P7dR8mSH/versions/x/fabric-api.jar","hashes":{"sha1":"` + known + `"}}]},
			"` + iris + `":{"project_id":"YL57xq9U","files":[{"url":"https://cdn.modrinth.com/data/YL57xq9U/versions/y/iris.jar","hashes":{"sha1":"` + iris + `"}}]}}`))
	}))
	defer srv.Close()
	old := ModrinthAPI
	ModrinthAPI = srv.URL
	defer func() { ModrinthAPI = old }()

	root := t.TempDir()
	write(t, filepath.Join(root, "auto/mods/stale.jar"), "stale from last run")
	write(t, filepath.Join(root, "files/mods/astral-class-0.17.9.jar"), "new astral")
	cfg := map[string]any{
		"minecraft": "1.21.1", "fabricLoader": "0.16.10", "managedDirs": []string{"mods"},
		"baseUrl":    "https://raw.githubusercontent.com/me/astral-pack/main/files/",
		"importMods": map[string]any{"from": inst, "exclude": []string{"ASTRAL-CLASS-"}, "clientOnly": []string{"main-menu-credits-"}},
	}
	b, _ := json.Marshal(cfg)
	write(t, filepath.Join(root, "pack.json"), string(b))

	m, rep, err := Build(context.Background(), root, srv.Client(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA == "" || strings.Contains(gotUA, "@") {
		t.Fatalf("user agent %q", gotUA)
	}
	byPath := map[string]patch.FileEntry{}
	for _, f := range m.Files {
		byPath[f.Path] = f
	}
	if len(m.Files) != 5 || !m.SideInfo {
		t.Fatalf("want 5 files with side info, got %v", m.Files)
	}
	if byPath["mods/iris-fabric-1.8.jar"].Side != "client" || byPath["mods/main-menu-credits-1.2.0.jar"].Side != "client" {
		t.Fatal("client-only mods not marked")
	}
	if byPath["mods/fabric-api-0.116.14+1.21.1.jar"].Side != "" || byPath["mods/ssteam-food-compat-0.9.0.jar"].Side != "" {
		t.Fatal("common mods must stay on both sides")
	}
	if !strings.HasPrefix(byPath["mods/fabric-api-0.116.14+1.21.1.jar"].URL, "https://cdn.modrinth.com/") {
		t.Fatal("fabric api should link to Modrinth")
	}
	own := byPath["mods/ssteam-food-compat-0.9.0.jar"]
	if own.URL != "https://raw.githubusercontent.com/me/astral-pack/main/auto/mods/ssteam-food-compat-0.9.0.jar" {
		t.Fatalf("own mod url %s", own.URL)
	}
	if _, err := os.Stat(filepath.Join(root, "auto/mods/ssteam-food-compat-0.9.0.jar")); err != nil {
		t.Fatal("own mod not copied for upload")
	}
	if _, err := os.Stat(filepath.Join(root, "auto/mods/stale.jar")); !os.IsNotExist(err) {
		t.Fatal("auto folder must be refreshed each run")
	}
	if len(rep.Excluded) != 1 || len(rep.AutoUploaded) != 2 || len(rep.FromModrinth) != 2 || len(rep.ClientOnly) != 2 {
		t.Fatalf("report %+v", rep)
	}
}

func sha1hex(s string) string { h := sha1.Sum([]byte(s)); return hex.EncodeToString(h[:]) }
