package main

import (
	"errors"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func start(path string, args ...string) error {
	c := exec.Command(path, args...)
	if e := c.Start(); e != nil {
		return e
	}
	go c.Wait()
	return nil
}
func (a *App) Reveal() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.dir == "" {
		return errors.New("No folder")
	}
	if runtime.GOOS == "darwin" {
		return start("/usr/bin/open", a.dir)
	}
	return start("explorer.exe", a.dir)
}
func (a *App) Copy(text string) error { return wr.ClipboardSetText(a.ctx, text) }
func (a *App) Launch(i int, task, version, targetImage string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		return e
	}
	defer r.Close()
	v, e := read(r)
	if e != nil {
		return e
	}
	if i < 1 || i > 9 || i > v.Ready || v.Steps[i].Prompt == "" || v.Hashes[i] != version {
		return errors.New("Stage locked or changed")
	}
	app := v.Steps[i].App
	path := ".director/tasks/" + dirs[i] + ".md"
	if i >= 6 && i <= 8 {
		found := targetImage == ""
		for _, key := range imageKeys(v.Text[i-3], i) {
			if targetImage != "" && key != targetImage {
				continue
			}
			found = true
			if e = archive(r, key); e != nil {
				return e
			}
		}
		if !found {
			return errors.New("Unknown target image")
		}
		if targetImage != "" {
			path = ".director/tasks/" + dirs[i] + "-" + filepath.Base(targetImage) + ".md"
		}
	}
	if e = archive(r, file(i)); e != nil {
		return e
	}
	if e = write(r, path, []byte(task)); e != nil {
		return e
	}
	if app == "Codex" {
		prompt := "Read " + path + " in this workspace and follow its instructions."
		if e = a.Copy(prompt); e != nil {
			return e
		}
		link := "codex://new?path=" + url.QueryEscape(a.dir) + "&prompt=" + url.QueryEscape(prompt)
		link = strings.ReplaceAll(link, "+", "%20")
		if runtime.GOOS == "darwin" {
			return start("/usr/bin/open", link)
		}
		return start("rundll32.exe", "url.dll,FileProtocolHandler", link)
	}
	s, e := settings()
	if e != nil {
		return e
	}
	target := s.Apps[app]
	if !filepath.IsAbs(target) {
		return errors.New("Configure a trusted application path")
	}
	if e = a.Copy(task); e != nil {
		return e
	}
	if runtime.GOOS == "darwin" && strings.EqualFold(filepath.Ext(target), ".app") {
		return start("/usr/bin/open", target)
	}
	if runtime.GOOS == "windows" && strings.EqualFold(filepath.Ext(target), ".exe") {
		return start(target)
	}
	return errors.New("Select an .app or .exe for this device")
}
