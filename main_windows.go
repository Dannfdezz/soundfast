package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var join = filepath.Join
var ui = syscall.NewLazyDLL("user32.dll")

func box(s string, flags uintptr) uintptr {
	t, _ := syscall.UTF16PtrFromString("SoundFast · Spotify")
	m, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	r, _, _ := ui.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags|0x10000)
	return r
}
func ask(s string) bool { return box(s, 36) == 6 }
func hidden(path string, args ...string) *exec.Cmd {
	cmd := exec.Command(path, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
func stopped() bool {
	for {
		b, e := hidden(join(os.Getenv("SystemRoot"), "System32", "tasklist.exe"), "/FI", "IMAGENAME eq Spotify.exe", "/NH").Output()
		must(e)
		if !bytes.Contains(bytes.ToLower(b), []byte("spotify.exe")) {
			return true
		}
		if box("Cierra Spotify por completo desde el icono junto al reloj. Después pulsa Reintentar.", 53) != 4 {
			return false
		}
	}
}
func main() {
	defer func() {
		if e := recover(); e != nil {
			box(fmt.Sprint(e), 16)
		}
	}()
	base := join(os.Getenv("APPDATA"), "Spotify")
	app := join(base, "Spotify.exe")
	if !exists(app) {
		if ask("Necesitas Spotify de escritorio instalado desde spotify.com. Esta versión no usa Microsoft Store. ¿Abrir la descarga oficial?") {
			must(exec.Command(join(os.Getenv("SystemRoot"), "explorer.exe"), "https://www.spotify.com/es/download/windows/").Start())
		}
		return
	}
	launch := func() { must(exec.Command(app).Start()) }
	if !exists(join(base, "prefs")) {
		box("Inicia sesión en Spotify, ciérralo y vuelve a abrir SoundFast.", 64)
		launch()
		return
	}
	home := join(os.Getenv("APPDATA"), "SoundFast")
	must(os.MkdirAll(home, 0700))
	live := join(base, "Apps")
	orig := join(home, "Original")
	marker := join(live, "xpui", "extensions", "soundfast.js")
	stock := exists(join(live, "xpui.spa"))
	installed := exists(marker) && !stock
	shift, _, _ := ui.NewProc("GetAsyncKeyState").Call(16)
	lock, e := syscall.UTF16PtrFromString("Local\\SoundFastSetup")
	must(e)
	h, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(lock)))
	if h == 0 || err == syscall.Errno(183) {
		box("Ya hay una instalación en curso.", 64)
		return
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	if !exists(live) && exists(join(orig, "xpui.spa")) {
		must(os.Rename(orig, live))
		box("Se ha recuperado la interfaz original. Abre otra vez SoundFast.", 64)
		return
	}
	if !installed && !stock {
		panic("Esta instalación ya está modificada o es incompatible. No se ha cambiado.")
	}
	if installed && !exists(join(orig, "xpui.spa")) {
		panic("Falta la copia original. No se ha cambiado Spotify.")
	}
	if installed && shift&0x8000 != 0 && len(os.Args) == 1 {
		if ask("¿Restaurar la interfaz original de Spotify? Se mantienen la cuenta y las listas.") && stopped() {
			old := join(home, fmt.Sprint("Anterior-", time.Now().UnixNano()))
			swap(live, orig, old)
			os.RemoveAll(old)
			launch()
		}
		return
	}
	p := Pack{3, string(asset("soundfast.js")), string(asset("user.css")), string(asset("color.ini"))}
	cache := join(home, "version.sfu")
	if exists(cache) {
		data, e := os.ReadFile(cache)
		must(e)
		p, e = readPack(data)
		must(e)
	}
	var update []byte
	if installed && len(os.Args) == 1 {
		raw := check(home)
		next, err := readPack(raw)
		if err != nil || next.Version <= p.Version {
			launch()
			return
		}
		update = raw
		p = next
	}
	if len(os.Args) > 1 {
		f := os.Args[1]
		i, e := os.Stat(f)
		must(e)
		if i.Size() > 4000000 {
			panic("Archivo demasiado grande.")
		}
		update, e = os.ReadFile(f)
		must(e)
		newPack, e := readPack(update)
		must(e)
		if newPack.Version <= p.Version {
			panic("Esta versión ya está instalada o es anterior.")
		}
		p = newPack
	}
	if !ask(fmt.Sprintf("¿Aplicar SoundFast r%d a Spotify de escritorio?\n\nIncluye tema, accesos al ecualizador y filtro experimental de anuncios. El cambio afecta también al acceso normal de Spotify. Se conservará la interfaz original.\n\nPara restaurar, abre este ejecutable manteniendo Mayús. La preparación puede tardar un minuto.", p.Version)) || !stopped() {
		return
	}
	tmp, e := os.MkdirTemp(home, "build-")
	must(e)
	defer os.RemoveAll(tmp)
	source := orig
	if stock {
		source = live
	}
	stage(base, source, tmp, p)
	tool := join(tmp, "tool")
	extract(tool)
	cmd := hidden(join(tool, "spicetify.exe"), "-n", "backup", "apply")
	cmd.Dir = tool
	cmd.Env = append(os.Environ(), "SPICETIFY_CONFIG="+join(tmp, "config"), "APPDATA="+join(tmp, "profile"), "USERPROFILE="+tmp)
	out, e := cmd.CombinedOutput()
	log := join(home, "instalacion.log")
	put(log, out)
	ready := join(tmp, "Apps")
	if e != nil || !exists(join(ready, "xpui", "extensions", "soundfast.js")) || !exists(join(ready, "xpui", "index.html")) || !exists(join(ready, "xpui", "helper", "spicetifyWrapper.js")) {
		panic("No se pudo preparar la interfaz. Tu Spotify sigue intacto. Registro en " + log)
	}
	if !stopped() {
		return
	}
	if stock {
		if exists(orig) {
			must(os.Rename(orig, join(home, fmt.Sprint("Original-", time.Now().UnixNano()))))
		}
		swap(live, ready, orig)
	} else {
		old := join(home, fmt.Sprint("Anterior-", time.Now().UnixNano()))
		swap(live, ready, old)
		os.RemoveAll(old)
	}
	if update != nil {
		put(cache+".tmp", update)
		must(os.Rename(cache+".tmp", cache))
	}
	put(join(home, "LICENSE-Spicetify.txt"), asset("LICENSE-Spicetify.txt"))
	launch()
}
