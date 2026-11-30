// verifypack checks a pushed pack repo: manifest validity and that every
// GitHub-hosted file in the manifest matches the committed file's SHA-256.
package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"astral-patcher/internal/patch"
)

func main() {
	repo, rawPrefix := os.Args[1], os.Args[2]
	raw, err := os.ReadFile(filepath.Join(repo, "manifest.json"))
	if err != nil {
		panic(err)
	}
	m, err := patch.ParseManifest(raw)
	if err != nil {
		fmt.Println("INVALID:", err)
		os.Exit(1)
	}
	hosts := map[string]int{}
	var gh, bad int
	var total int64
	for _, f := range m.Files {
		total += f.Size
		u, _ := url.Parse(f.URL)
		hosts[u.Host]++
		if strings.HasPrefix(f.URL, rawPrefix) {
			gh++
			rel, _ := url.PathUnescape(strings.TrimPrefix(f.URL, rawPrefix))
			sum, err := patch.FileSHA256(filepath.Join(repo, filepath.FromSlash(rel)))
			if err != nil || sum != f.SHA256 {
				bad++
				fmt.Println("MISMATCH:", f.Path, err)
			}
		}
	}
	fmt.Printf("valid manifest: pack %s, mc %s, fabric %s, server %+v\n", m.PackVersion, m.Minecraft, m.FabricLoader, m.Server)
	fmt.Printf("files %d (%.0f MB), github-hosted %d, mismatches %d, hosts %v, managed %v\n", len(m.Files), float64(total)/1e6, gh, bad, hosts, m.ManagedDirs)
}
