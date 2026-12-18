package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSigned(t *testing.T) {
	b, e := os.ReadFile("SoundFast.sfu")
	must(e)
	p, e := readPack(b)
	if e != nil || p.Version != 3 || p.JS != string(asset("soundfast.js")) || p.Colors != string(asset("color.ini")) || p.CSS != string(asset("user.css")) {
		t.Fatal("release mismatch", e)
	}
	b[64] ^= 1
	if _, e = readPack(b); e == nil {
		t.Fatal("tampered package accepted")
	}
}
func TestTools(t *testing.T) {
	root := t.TempDir()
	extract(root)
	for _, n := range []string{"spicetify.exe", "jsHelper/spicetifyWrapper.js", "css-map.json"} {
		if !exists(filepath.Join(root, n)) {
			t.Fatal(n)
		}
	}
}
func TestRestore(t *testing.T) {
	dir := t.TempDir()
	path := func(n string) string { return filepath.Join(dir, n) }
	put(path("Apps/xpui.spa"), []byte("original"))
	put(path("Apps/metadata/custom.bin"), []byte("extra"))
	put(path("spotify.exe"), []byte("stub"))
	stage(dir, path("Apps"), path("build"), Pack{3, "javascript", "css", "colors"})
	cfg, e := os.ReadFile(path("build/config/config-xpui.ini"))
	must(e)
	if !exists(path("build/Apps/metadata/custom.bin")) {
		t.Fatal("custom file not copied")
	}
	if !strings.Contains(string(cfg), "spotify_path = "+path("build")) {
		t.Fatal("not staged")
	}
	put(path("new/custom"), []byte("changed"))
	swap(path("Apps"), path("new"), path("old"))
	swap(path("Apps"), path("old"), path("archived"))
	if !exists(path("Apps/xpui.spa")) || !exists(path("Apps/metadata/custom.bin")) {
		t.Fatal("restore failed")
	}
	func() { defer func() { recover() }(); swap(path("Apps"), path("missing"), path("old")) }()
	if !exists(path("Apps/xpui.spa")) {
		t.Fatal("rollback failed")
	}
}
