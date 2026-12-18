package main

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed win.zip public.key soundfast.js user.css color.ini LICENSE-Spicetify.txt
var assets embed.FS

type Pack struct {
	Version         int
	JS, CSS, Colors string
}

func asset(n string) []byte { b, e := assets.ReadFile(n); must(e); return b }
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func exists(s string) bool { _, e := os.Stat(s); return e == nil }
func put(path string, b []byte) {
	must(os.MkdirAll(filepath.Dir(path), 0700))
	must(os.WriteFile(path, b, 0600))
}
func copyFile(src, dst string) {
	f, e := os.Open(src)
	must(e)
	defer f.Close()
	must(os.MkdirAll(filepath.Dir(dst), 0700))
	g, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	must(e)
	_, e = io.Copy(g, f)
	ce := g.Close()
	must(e)
	must(ce)
}
func readPack(raw []byte) (Pack, error) {
	var p Pack
	if len(raw) < 65 || len(raw) > 4000000 || !ed25519.Verify(asset("public.key"), raw[64:], raw[:64]) {
		return p, fmt.Errorf("La firma de la actualización no es válida.")
	}
	if json.Unmarshal(raw[64:], &p) != nil || p.Version <= 2 || p.JS == "" || p.CSS == "" || p.Colors == "" {
		return p, fmt.Errorf("Paquete incompleto o antiguo.")
	}
	return p, nil
}
func extract(dir string) {
	b := asset("win.zip")
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "c5a723d31eae529ba13f6922a7a027124238c7f3da7edd182a73eab03c447e9e" {
		panic("Error de integridad del motor.")
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	must(e)
	for _, f := range z.File {
		if f.FileInfo().IsDir() || !filepath.IsLocal(f.Name) {
			continue
		}
		stream, e := f.Open()
		must(e)
		data, e := io.ReadAll(stream)
		stream.Close()
		must(e)
		put(filepath.Join(dir, f.Name), data)
	}
	put(filepath.Join(dir, "LICENSE.txt"), asset("LICENSE-Spicetify.txt"))
}
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("Tipo de archivo no compatible dentro de Apps. Se ha conservado intacto.")
		}
		copyFile(path, target)
		return nil
	})
}
func stage(base, original, tmp string, p Pack) {
	files, e := os.ReadDir(base)
	must(e)
	for _, f := range files {
		name := strings.ToLower(f.Name())
		if name == "spotify.exe" || name == "spotify.dll" || strings.HasPrefix(name, "v8_context_snapshot") && strings.HasSuffix(name, ".bin") {
			copyFile(filepath.Join(base, f.Name()), filepath.Join(tmp, f.Name()))
		}
	}
	files, e = os.ReadDir(original)
	must(e)
	for _, f := range files {
		name := f.Name()
		if name == "." || name == ".." || strings.ContainsAny(name, `/\:`) {
			panic("Nombre de archivo no válido dentro de Apps. Se ha conservado intacto.")
		}
		src := filepath.Join(original, name)
		dst := filepath.Join(tmp, "Apps", name)
		if f.IsDir() {
			if err := copyTree(src, dst); err != nil {
				panic(err)
			}
		} else if f.Type().IsRegular() {
			copyFile(src, dst)
		} else {
			panic("Tipo de archivo no compatible dentro de Apps. Se ha conservado intacto.")
		}
	}
	if !exists(filepath.Join(tmp, "Apps", "xpui.spa")) {
		panic("No se encontró la interfaz original de Spotify.")
	}
	cfg := filepath.Join(tmp, "config")
	put(filepath.Join(cfg, "Extensions", "soundfast.js"), []byte(p.JS))
	put(filepath.Join(cfg, "Themes", "SoundFast", "user.css"), []byte(p.CSS))
	put(filepath.Join(cfg, "Themes", "SoundFast", "color.ini"), []byte(p.Colors))
	put(filepath.Join(cfg, "config-xpui.ini"), []byte(fmt.Sprintf(`[Setting]
spotify_path = %s
prefs_path = %s
current_theme = SoundFast
color_scheme = SoundFast
inject_css = 1
replace_colors = 1
inject_theme_js = 0
check_spicetify_update = 0
[Preprocesses]
expose_apis = 1
[AdditionalOptions]
extensions = soundfast.js
experimental_features = 0
home_config = 0
[Backup]
`, tmp, filepath.Join(base, "prefs"))))
}
func swap(live, ready, backup string) {
	must(os.Rename(live, backup))
	if e := os.Rename(ready, live); e != nil {
		if err := os.Rename(backup, live); err != nil {
			panic(fmt.Sprintf("Restaura la carpeta %s como Apps. %v", backup, err))
		}
		panic(e)
	}
}
