package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func check(home string) []byte {
	stamp := filepath.Join(home, "last-check")
	if info, e := os.Stat(stamp); e == nil && time.Since(info.ModTime()) < 24*time.Hour {
		return nil
	}
	client := http.Client{Timeout: 4 * time.Second}
	r, e := client.Get("https://github.com/Dannfdezz/soundfast/releases/latest/download/SoundFast.sfu")
	if e != nil {
		return nil
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, 4000001))
	if e != nil {
		return nil
	}
	if _, e = readPack(b); e != nil {
		return nil
	}
	_ = os.WriteFile(stamp, []byte("ok"), 0600)
	return b
}
