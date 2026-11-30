package patch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

type fixture struct {
	srv       *httptest.Server
	files     map[string][]byte
	hits      atomic.Int64
	manifest  *Manifest
	badSHAFor string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{files: map[string][]byte{
		"mods/astral-class.jar": []byte("astral jar v2"),
		"mods/fabric-api.jar":   []byte("fabric api"),
		"config/astral.json":    []byte(`{"default":true}`),
	}}
	mux := http.NewServeMux()
	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		p := strings.TrimPrefix(r.URL.Path, "/files/")
		b, ok := f.files[p]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("t") == "" {
			http.Error(w, "no cache buster", 400)
			return
		}
		json.NewEncoder(w).Encode(f.manifest)
	})
	mux.HandleFunc("/v2/versions/loader/1.21.1/0.16.10/profile/json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":"fabric-loader-0.16.10-1.21.1","inheritsFrom":"1.21.1","type":"release",
			"mainClass":"net.fabricmc.loader.impl.launch.knot.KnotClient",
			"arguments":{"game":[],"jvm":["-DFabricMcEmu= net.minecraft.client.main.Main "]},
			"libraries":[{"name":"net.fabricmc:fabric-loader:0.16.10","url":"https://maven.fabricmc.net/"}]}`)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)

	no := false
	m := &Manifest{
		PackName: "ASTRAL CLASS", PackVersion: "0.17.9", Minecraft: "1.21.1", FabricLoader: "0.16.10",
		Notice: "테스트 공지", JavaArgs: "-Xmx4G", ManagedDirs: []string{"mods"},
		Server: &ServerInfo{Name: "ASTRAL", Address: "play.example.com"},
	}
	for _, p := range []string{"mods/astral-class.jar", "mods/fabric-api.jar", "config/astral.json"} {
		e := FileEntry{Path: p, URL: f.srv.URL + "/files/" + p, SHA256: sum(f.files[p]), Size: int64(len(f.files[p]))}
		if p == "config/astral.json" {
			e.Overwrite = &no
		}
		m.Files = append(m.Files, e)
	}
	f.manifest = m
	return f
}

func TestSyncDownloadsSkipsAndBacksUpStrays(t *testing.T) {
	f := newFixture(t)
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "mods/astral-class.jar"), "old jar")
	mustWrite(t, filepath.Join(dir, "mods/old-removed-mod.jar"), "stray")
	mustWrite(t, filepath.Join(dir, "config/astral.json"), `{"player":"edited"}`)
	mustWrite(t, filepath.Join(dir, "saves/world/level.dat"), "world")

	s := &Syncer{Client: f.srv.Client(), InstanceDir: dir, Now: func() time.Time { return time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC) }}
	res, err := s.Sync(context.Background(), f.manifest)
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, "mods/astral-class.jar")); got != "astral jar v2" {
		t.Fatalf("jar not updated: %q", got)
	}
	if got := read(t, filepath.Join(dir, "config/astral.json")); got != `{"player":"edited"}` {
		t.Fatalf("player-edited config overwritten: %q", got)
	}
	if got := read(t, filepath.Join(dir, "saves/world/level.dat")); got != "world" {
		t.Fatal("world touched")
	}
	if _, err := os.Stat(filepath.Join(dir, "mods/old-removed-mod.jar")); !os.IsNotExist(err) {
		t.Fatal("stray mod should be moved out of mods/")
	}
	backup := filepath.Join(dir, ".launcher-backup/20261128-120000/mods/old-removed-mod.jar")
	if got := read(t, backup); got != "stray" {
		t.Fatalf("stray mod not preserved in backup: %q", got)
	}
	if len(res.Downloaded) != 2 || len(res.MovedAway) != 1 {
		t.Fatalf("unexpected result %+v", res)
	}

	// Second run: everything up to date, no network downloads.
	before := f.hits.Load()
	res, err = s.Sync(context.Background(), f.manifest)
	if err != nil {
		t.Fatal(err)
	}
	if f.hits.Load() != before || len(res.Downloaded) != 0 {
		t.Fatalf("second sync should not download, got %v", res.Downloaded)
	}
}

func TestSyncRejectsBadHashAndLeavesOldFile(t *testing.T) {
	f := newFixture(t)
	f.manifest.Files[0].SHA256 = strings.Repeat("0", 64)
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "mods/astral-class.jar"), "old jar")
	s := &Syncer{Client: f.srv.Client(), InstanceDir: dir}
	if _, err := s.Sync(context.Background(), f.manifest); err == nil || !strings.Contains(err.Error(), "검증 실패") {
		t.Fatalf("want hash error, got %v", err)
	}
	if got := read(t, filepath.Join(dir, "mods/astral-class.jar")); got != "old jar" {
		t.Fatal("old file must survive a failed download")
	}
	if _, err := os.Stat(filepath.Join(dir, "mods/astral-class.jar.part")); !os.IsNotExist(err) {
		t.Fatal(".part file left behind")
	}
}

func TestManifestValidationBlocksUnsafePaths(t *testing.T) {
	base := func() Manifest {
		return Manifest{Minecraft: "1.21.1", FabricLoader: "0.16.10",
			Files: []FileEntry{{Path: "mods/a.jar", URL: "https://x/a", SHA256: strings.Repeat("a", 64)}}}
	}
	bad := map[string]func(*Manifest){
		"dotdot":        func(m *Manifest) { m.Files[0].Path = "../evil.jar" },
		"absolute":      func(m *Manifest) { m.Files[0].Path = "/etc/passwd" },
		"drive":         func(m *Manifest) { m.Files[0].Path = "C:/Windows/x" },
		"backslash":     func(m *Manifest) { m.Files[0].Path = "mods\\..\\x" },
		"saves file":    func(m *Manifest) { m.Files[0].Path = "saves/world/level.dat" },
		"managed saves": func(m *Manifest) { m.ManagedDirs = []string{"saves"} },
		"managed root":  func(m *Manifest) { m.ManagedDirs = []string{"."} },
		"dup":           func(m *Manifest) { m.Files = append(m.Files, m.Files[0]); m.Files[1].Path = "MODS/A.jar" },
		"sha":           func(m *Manifest) { m.Files[0].SHA256 = "abc" },
		"url":           func(m *Manifest) { m.Files[0].URL = "file:///c:/x" },
		"server":        func(m *Manifest) { m.Server = &ServerInfo{Address: "bad host;rm"} },
		"port":          func(m *Manifest) { m.Server = &ServerInfo{Address: "a.com:99999"} },
		"mc":            func(m *Manifest) { m.Minecraft = "../1.21" },
	}
	for name, mut := range bad {
		m := base()
		mut(&m)
		if err := m.Validate(); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
	m := base()
	if err := m.Validate(); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
}

func TestInstallVersionAddsQuickPlay(t *testing.T) {
	f := newFixture(t)
	mc := t.TempDir()
	id, err := InstallVersion(context.Background(), f.srv.Client(), f.srv.URL, mc, "astral-class", f.manifest)
	if err != nil {
		t.Fatal(err)
	}
	if id != "astral-class-1.21.1-fabric-0.16.10" {
		t.Fatalf("id %s", id)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(read(t, filepath.Join(mc, "versions", id, id+".json"))), &v); err != nil {
		t.Fatal(err)
	}
	if v["id"] != id || v["inheritsFrom"] != "1.21.1" {
		t.Fatalf("bad version json %v", v)
	}
	game := v["arguments"].(map[string]any)["game"].([]any)
	if len(game) != 2 || game[0] != "--quickPlayMultiplayer" || game[1] != "play.example.com:25565" {
		t.Fatalf("quick play args %v", game)
	}
	if _, err := os.Stat(filepath.Join(mc, "versions", id, id+".jar")); err != nil {
		t.Fatal("empty jar missing")
	}

	// Server address change rewrites args; no server removes them.
	f.manifest.Server = &ServerInfo{Address: "new.example.com:25570"}
	InstallVersion(context.Background(), f.srv.Client(), f.srv.URL, mc, "astral-class", f.manifest)
	if !strings.Contains(read(t, filepath.Join(mc, "versions", id, id+".json")), "new.example.com:25570") {
		t.Fatal("server change not applied")
	}
	f.manifest.Server.ManualConnect = true
	f.manifest.JavaModules = []string{"jdk.incubator.vector"}
	if _, err := InstallVersion(context.Background(), f.srv.Client(), f.srv.URL, mc, "astral-class", f.manifest); err != nil {
		t.Fatal(err)
	}
	versionJSON := read(t, filepath.Join(mc, "versions", id, id+".json"))
	if strings.Contains(versionJSON, "quickPlay") || !strings.Contains(versionJSON, "--add-modules=jdk.incubator.vector") {
		t.Fatalf("manual connection or Java module argument missing: %s", versionJSON)
	}
	f.manifest.Server = nil
	InstallVersion(context.Background(), f.srv.Client(), f.srv.URL, mc, "astral-class", f.manifest)
	if strings.Contains(read(t, filepath.Join(mc, "versions", id, id+".json")), "quickPlay") {
		t.Fatal("quick play should be removed when no server is set")
	}
}

func TestSaveGameDirPreservesLauncherSettings(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "launcher.json")
	mustWrite(t, configPath, `{"manifestUrl":"https://example.com/manifest.json","profileKey":"astral-test"}`)
	gameDir := filepath.Join(t.TempDir(), "ASTRAL")
	if err := SaveGameDir(dir, gameDir); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig([]byte(`{"gameFolder":".astralclass"}`), dir)
	if err != nil {
		t.Fatal(err)
	}
	_, actual, err := cfg.Paths()
	if err != nil || actual != gameDir || cfg.ProfileKey != "astral-test" || cfg.ManifestURL != "https://example.com/manifest.json" {
		t.Fatalf("game folder or existing settings changed: %+v, %q, %v", cfg, actual, err)
	}
	if err := SaveGameDir(dir, "relative"); err == nil {
		t.Fatal("relative folder should be rejected")
	}
}

func TestLauncherProfilePreservesOtherProfiles(t *testing.T) {
	mc := t.TempDir()
	orig := `{"profiles":{"abc":{"name":"내 프로필","lastVersionId":"1.20.4","type":"custom"},
		"astral-class":{"name":"old","javaArgs":"-Xmx8G","created":"2025-01-01T00:00:00.000Z"}},
		"settings":{"locale":"ko_kr"},"version":3,"clientToken":"keep-me"}`
	mustWrite(t, filepath.Join(mc, "launcher_profiles.json"), orig)
	mustWrite(t, filepath.Join(mc, "launcher_profiles_microsoft_store.json"), `{"profiles":{}}`)

	paths, err := WriteLauncherProfile(mc, ProfileSpec{Key: "astral-class", Name: "ASTRAL CLASS",
		VersionID: "astral-class-1.21.1-fabric-0.16.10", GameDir: "/g", JavaArgs: "-Xmx4G"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("both profile files should be updated: %v", paths)
	}
	var root map[string]any
	json.Unmarshal([]byte(read(t, filepath.Join(mc, "launcher_profiles.json"))), &root)
	profiles := root["profiles"].(map[string]any)
	if profiles["abc"].(map[string]any)["name"] != "내 프로필" || root["clientToken"] != "keep-me" {
		t.Fatal("other launcher data lost")
	}
	a := profiles["astral-class"].(map[string]any)
	if a["javaArgs"] != "-Xmx8G" || a["created"] != "2025-01-01T00:00:00.000Z" {
		t.Fatalf("player's own memory setting overwritten: %v", a)
	}
	if a["lastVersionId"] != "astral-class-1.21.1-fabric-0.16.10" || a["gameDir"] != "/g" || a["name"] != "ASTRAL CLASS" {
		t.Fatalf("profile not updated: %v", a)
	}
	if read(t, filepath.Join(mc, "launcher_profiles.json.bak")) != orig {
		t.Fatal("backup missing")
	}

	// A corrupt profile file is left alone.
	mustWrite(t, filepath.Join(mc, "launcher_profiles.json"), "{broken")
	if _, err := WriteLauncherProfile(mc, ProfileSpec{Key: "astral-class"}, time.Now()); err == nil {
		t.Fatal("corrupt file should not be overwritten")
	}
	if read(t, filepath.Join(mc, "launcher_profiles.json")) != "{broken" {
		t.Fatal("corrupt file modified")
	}
}

func TestUpdateEndToEnd(t *testing.T) {
	previousVersion := LauncherVersion
	LauncherVersion = "1.0.0"
	t.Cleanup(func() { LauncherVersion = previousVersion })
	f := newFixture(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("APPDATA", home)
	f.manifest.Launcher = &LauncherInfo{Version: "1.0.1", DownloadURL: "https://example.com"}
	cfg, err := LoadConfig([]byte(`{"manifestUrl":"`+f.srv.URL+`/manifest.json","profileKey":"astral-class","gameFolder":".astralclass","fabricMeta":"`+f.srv.URL+`"}`), "")
	if err != nil {
		t.Fatal(err)
	}
	var events []Event
	out, err := Update(context.Background(), cfg, f.srv.Client(), func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatal(err)
	}
	if !out.NewerApp {
		t.Fatal("newer launcher not detected")
	}
	if read(t, filepath.Join(home, ".astralclass/mods/fabric-api.jar")) != "fabric api" {
		t.Fatal("mods not installed into game folder")
	}
	if _, err := os.Stat(filepath.Join(home, ".minecraft/launcher_profiles.json")); err != nil {
		t.Fatal("profile not created")
	}
	if len(events) == 0 || events[1].Type != "notice" || events[1].Message != "테스트 공지" {
		t.Fatalf("notice not reported: %+v", events)
	}
}

func TestLoadConfigOverridesAndPlaceholder(t *testing.T) {
	def := []byte(`{"manifestUrl":"https://raw.githubusercontent.com/YOUR_GITHUB_ID/astral-pack/main/manifest.json","profileKey":"astral-class","gameFolder":".astralclass"}`)
	if _, err := LoadConfig(def, t.TempDir()); err == nil {
		t.Fatal("placeholder URL must be rejected")
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "launcher.json"), `{"manifestUrl":"https://raw.githubusercontent.com/me/pack/main/manifest.json"}`)
	c, err := LoadConfig(def, dir)
	if err != nil || c.ProfileKey != "astral-class" || !strings.Contains(c.ManifestURL, "/me/") {
		t.Fatalf("override failed: %v %+v", err, c)
	}
	mustWrite(t, filepath.Join(dir, "launcher.json"), `{"manifestUrl":"https://x/m.json","gameFolder":"../evil"}`)
	if _, err := LoadConfig(def, dir); err == nil {
		t.Fatal("bad gameFolder accepted")
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{{"1.0.1", "1.0.0", 1}, {"1.2.10", "1.2.9", 1}, {"1.0", "1.0.0", 0}, {"0.9", "1.0", -1}}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("%s vs %s = %d", c.a, c.b, got)
		}
	}
}

func mustWrite(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
