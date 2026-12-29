package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"github.com/fsnotify/fsnotify"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"os"
	"path/filepath"
	platform "runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed all:frontend/dist
var ui embed.FS

type App struct {
	ctx     context.Context
	mu      sync.Mutex
	dir     string
	watch   *fsnotify.Watcher
	unsaved atomic.Bool
}

func main() {
	a := &App{}
	err := wails.Run(&options.App{Title: "Director Studio", Width: 1410, Height: 900, MinWidth: 1080, MinHeight: 700,
		BackgroundColour: options.NewRGB(16, 17, 22), AssetServer: &assetserver.Options{Assets: ui},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "798f6941-9689-42d4-88c4-b93ffa5a36b9",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				if a.ctx != nil {
					runtime.WindowUnminimise(a.ctx)
					runtime.WindowShow(a.ctx)
				}
			},
		},
		OnBeforeClose: a.beforeClose,
		OnStartup:     func(c context.Context) { a.ctx = c }, Bind: []interface{}{a}})
	if err != nil {
		println(err.Error())
	}
}

type Settings struct {
	DoubaoPrefillPath string `json:"DoubaoPrefillPath,omitempty"`
	Root              string
	Recent            []string
	Apps              map[string]string
	Defaults          []Step
	Detected          map[string]string `json:"Detected,omitempty"`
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
	if strings.TrimSpace(string(b)) == "null" || json.Unmarshal(b, &s) != nil || len(s.Defaults) != len(dirs) || s.Apps == nil {
		return Settings{}, invalidSettings
	}
	return s, nil
}

var invalidSettings = errors.New("偏好配置损坏，请备份并重置偏好")

func (a *App) ResetBrokenSettings() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := settings(); !errors.Is(err, invalidSettings) || a.dir != "" {
		return errors.New("当前配置无法重置，请重试")
	}
	p, err := config()
	if err != nil {
		return err
	}
	return os.Rename(p, p+time.Now().Format(".20060102-150405.000000000.bak"))
}

func (a *App) Settings() (Settings, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, e := settings()
	if e == nil {
		s.Detected = detectApps()
		target := s.Apps["豆包"]
		if !installedApp(target) {
			target = s.Detected["豆包"]
		}
		s.DoubaoPrefillPath = doubaoPrefillPath(target)
	}
	return s, e
}
func saveSettings(s Settings) error {
	s.Detected = nil
	s.DoubaoPrefillPath = ""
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
	if len(s.Defaults) != len(dirs) || s.Apps == nil {
		return errors.New("偏好配置不完整")
	}
	s.Root = old.Root
	s.Recent = old.Recent
	return saveSettings(s)
}
func (a *App) Folder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{CanCreateDirectories: true})
}
func (a *App) SelectApp() (string, error) {
	pattern := "*.app"
	if platform.GOOS == "windows" {
		pattern = "*.exe"
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Filters: []runtime.FileFilter{{DisplayName: "Application", Pattern: pattern}}})
	if err == nil && path != "" && !installedApp(path) {
		return "", errors.New("请选择当前系统可用的应用程序")
	}
	return path, err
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
	if e = w.Add(p); e != nil {
		w.Close()
		return e
	}
	for _, dir := range dirs {
		path := filepath.Join(p, dir)
		if directory(path) {
			if e = w.Add(path); e != nil {
				w.Close()
				return e
			}
		}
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
				// Only stage outputs and their directories affect the editor.
				parent := filepath.Dir(ev.Name)
				if parent == p {
					if !slices.Contains(dirs, filepath.Base(ev.Name)) {
						continue
					}
				} else {
					stage := slices.Index(dirs, filepath.Base(parent))
					if stage < 0 || filepath.Dir(parent) != p {
						continue
					}
					image := stage >= 6 && stage <= 8 && strings.HasSuffix(ev.Name, ".png")
					if !image && filepath.Base(ev.Name) != filepath.Base(file(stage)) {
						continue
					}
				}
				if ev.Has(fsnotify.Create) {
					if info, err := os.Lstat(ev.Name); err == nil && info.IsDir() {
						_ = w.Add(ev.Name)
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

func (a *App) SetUnsaved(value bool) {
	a.unsaved.Store(value)
}

func (a *App) beforeClose(ctx context.Context) bool {
	if !a.unsaved.Load() {
		return false
	}
	answer, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type: runtime.QuestionDialog, Title: "尚未保存",
		Message: "有尚未保存的修改，确定放弃并退出吗？",
		Buttons: []string{"No", "Yes"}, DefaultButton: "No", CancelButton: "No",
	})
	return err != nil || answer != "Yes"
}
