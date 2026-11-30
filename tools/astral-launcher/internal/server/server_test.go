package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"astral-patcher/internal/patch"
)

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

type fx struct {
	srv      *httptest.Server
	manifest *patch.Manifest
	jarHits  atomic.Int64
}

func newFx(t *testing.T) *fx {
	f := &fx{}
	files := map[string][]byte{
		"mods/ai-jobs.jar":    []byte("astral"),
		"mods/fabric-api.jar": []byte("fapi"),
		"mods/sodium.jar":     []byte("sodium"),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		w.Write(files[strings.TrimPrefix(r.URL.Path, "/files/")])
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(f.manifest) })
	mux.HandleFunc("/v2/versions/installer", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"version":"1.1.1","stable":false},{"version":"1.1.0","stable":true}]`))
	})
	mux.HandleFunc("/v2/versions/loader/1.21.1/0.20.1/1.1.0/server/jar", func(w http.ResponseWriter, r *http.Request) {
		f.jarHits.Add(1)
		w.Write([]byte(strings.Repeat("J", 4096)))
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	m := &patch.Manifest{Minecraft: "1.21.1", FabricLoader: "0.20.1", ManagedDirs: []string{"mods"}, SideInfo: true}
	for _, p := range []string{"mods/ai-jobs.jar", "mods/fabric-api.jar", "mods/sodium.jar"} {
		e := patch.FileEntry{Path: p, URL: f.srv.URL + "/files/" + p, SHA256: sum(files[p]), Size: int64(len(files[p]))}
		if p == "mods/sodium.jar" {
			e.Side = "client"
		}
		m.Files = append(m.Files, e)
	}
	f.manifest = m
	return f
}

func write(t *testing.T, p, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestServerUpdate(t *testing.T) {
	f := newFx(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "world/level.dat"), "world")
	write(t, filepath.Join(dir, "server.properties"), "motd=hi")
	write(t, filepath.Join(dir, "config/x.toml"), "cfg")
	write(t, filepath.Join(dir, "mods/sodium.jar"), "sodium")         // client-only, must leave
	write(t, filepath.Join(dir, "mods/old-astral-0.17.2.jar"), "old") // stale
	write(t, filepath.Join(dir, "extra-mods/server-only.jar"), "srv") // kept
	write(t, filepath.Join(dir, "server-updater.json"), `{"manifestUrl":"`+f.srv.URL+`/manifest.json","fabricMeta":"`+f.srv.URL+`"}`)

	c, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Update(context.Background(), dir, c, f.srv.Client(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"mods/ai-jobs.jar", "mods/fabric-api.jar", "mods/server-only.jar", ServerJar} {
		if !exists(filepath.Join(dir, p)) {
			t.Errorf("%s missing", p)
		}
	}
	for _, p := range []string{"mods/sodium.jar", "mods/old-astral-0.17.2.jar"} {
		if exists(filepath.Join(dir, p)) {
			t.Errorf("%s should be moved to backup", p)
		}
	}
	for p, want := range map[string]string{"world/level.dat": "world", "server.properties": "motd=hi", "config/x.toml": "cfg"} {
		b, _ := os.ReadFile(filepath.Join(dir, p))
		if string(b) != want {
			t.Errorf("%s touched", p)
		}
	}
	if !res.JarUpdated || len(res.Sync.MovedAway) != 2 {
		t.Fatalf("result %+v %+v", res, res.Sync)
	}

	// Second run: nothing to download, jar not refetched, extra kept.
	res, err = Update(context.Background(), dir, c, f.srv.Client(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.JarUpdated || f.jarHits.Load() != 1 || len(res.Sync.Downloaded) != 0 || !exists(filepath.Join(dir, "mods/server-only.jar")) {
		t.Fatalf("second run not idempotent: %+v", res.Sync)
	}
}

func TestServerRefusesManifestWithoutSideInfo(t *testing.T) {
	f := newFx(t)
	f.manifest.SideInfo = false
	dir := t.TempDir()
	c := &Config{ManifestURL: f.srv.URL + "/manifest.json", FabricMeta: f.srv.URL}
	if _, err := Update(context.Background(), dir, c, f.srv.Client(), nil); err == nil || !strings.Contains(err.Error(), "packtool") {
		t.Fatalf("want side info error, got %v", err)
	}
	if exists(filepath.Join(dir, "mods")) {
		t.Fatal("nothing should be installed")
	}
}

func TestEULA(t *testing.T) {
	dir := t.TempDir()
	if EULAAccepted(dir) {
		t.Fatal("no file")
	}
	write(t, filepath.Join(dir, "eula.txt"), "eula=false\n")
	if EULAAccepted(dir) {
		t.Fatal("false accepted")
	}
	AcceptEULA(dir, time.Now())
	if !EULAAccepted(dir) {
		t.Fatal("not accepted")
	}
}
