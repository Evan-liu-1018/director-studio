package main

import (
	"context"
	"embed"
	"encoding/json"
	"github.com/fsnotify/fsnotify"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed all:frontend/dist
var ui embed.FS

type App struct {
	ctx   context.Context
	mu    sync.Mutex
	dir   string
	watch *fsnotify.Watcher
}

func main() {
	a := &App{}
	err := wails.Run(&options.App{Title: "Director Studio", Width: 1410, Height: 900, MinWidth: 1080, MinHeight: 700,
		BackgroundColour: options.NewRGB(16, 17, 22), AssetServer: &assetserver.Options{Assets: ui},
		OnStartup: func(c context.Context) { a.ctx = c }, Bind: []interface{}{a}})
	if err != nil {
		println(err.Error())
	}
}

type Settings struct {
	Recent   []string
	Apps     map[string]string
	Defaults []Step
}

func config() (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	p = filepath.Join(p, "DirectorStudio")
	return filepath.Join(p, "settings.json"), os.MkdirAll(p, 0700)
}
func settings() (Settings, error) {
	s := Settings{Apps: map[string]string{}, Recent: []string{}, Defaults: blank()}
	p, e := config()
	if e != nil {
		return s, e
	}
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return s, e
	}
	e = json.Unmarshal(b, &s)
	return s, e
}
func (a *App) Settings() (Settings, error) { a.mu.Lock(); defer a.mu.Unlock(); return settings() }
func saveSettings(s Settings) error {
	p, e := config()
	if e != nil {
		return e
	}
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	if e = os.WriteFile(p+".tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename(p+".tmp", p)
}
func (a *App) Configure(s Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	old, e := settings()
	if e != nil {
		return e
	}
	s.Recent = old.Recent
	return saveSettings(s)
}
func (a *App) Folder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{CanCreateDirectories: true})
}
func (a *App) SelectApp() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Filters: []runtime.FileFilter{{DisplayName: "Application", Pattern: "*.app;*.exe"}}})
}
func (a *App) CloseProject() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.watch != nil {
		a.watch.Close()
		a.watch = nil
	}
	a.dir = ""
}
func (a *App) monitor(p string) error {
	w, e := fsnotify.NewWatcher()
	if e != nil {
		return e
	}
	add := func() error {
		return filepath.WalkDir(p, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != p && (strings.HasPrefix(d.Name(), ".") || d.Name() == "exports") {
					return filepath.SkipDir
				}
				return w.Add(path)
			}
			return nil
		})
	}
	if e = add(); e != nil {
		w.Close()
		return e
	}
	if a.watch != nil {
		a.watch.Close()
	}
	a.watch = w
	a.dir = p
	go func() {
		var tick <-chan time.Time
		for {
			select {
			case ev, ok := <-w.Events:
				if !ok {
					return
				}
				if ev.Has(fsnotify.Create) {
					if info, err := os.Lstat(ev.Name); err == nil && info.IsDir() {
						_ = add()
					}
				}
				tick = time.After(380 * time.Millisecond)
			case _, ok := <-w.Errors:
				if !ok {
					return
				}
				tick = time.After(time.Second)
			case <-tick:
				tick = nil
				runtime.EventsEmit(a.ctx, "updated", p)
			}
		}
	}()
	return nil
}
