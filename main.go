package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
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
	ctx     atomic.Pointer[context.Context]
	mu      sync.Mutex
	dir     string
	watch   *fsnotify.Watcher
	unsaved atomic.Bool
}

// The Wails context is stored on startup, so readers may run before it exists.
// Returning Background is only a defensive fallback: Wails runtime calls still need a live context.
func (a *App) context() context.Context {
	if c := a.ctx.Load(); c != nil {
		return *c
	}
	return context.Background()
}

func main() {
	a := &App{}
	err := wails.Run(&options.App{Title: "Director Studio", Width: 1410, Height: 900, MinWidth: 1080, MinHeight: 700,
		BackgroundColour: options.NewRGB(16, 17, 22), AssetServer: &assetserver.Options{Assets: ui},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "798f6941-9689-42d4-88c4-b93ffa5a36b9",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				if c := a.ctx.Load(); c != nil {
					runtime.WindowUnminimise(*c)
					runtime.WindowShow(*c)
				}
			},
		},
		OnBeforeClose: a.beforeClose,
		OnStartup:     func(c context.Context) { a.ctx.Store(&c) }, Bind: []interface{}{a}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

type Settings struct {
	WorkBuddyPrefillPath string `json:"WorkBuddyPrefillPath,omitempty"`
	Root                 string
	Recent               []string
	Apps                 map[string]string
	Defaults             []Step
	Detected             map[string]string `json:"Detected,omitempty"`
}

func config() (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	p = filepath.Join(p, "DirectorStudio")
	return filepath.Join(p, "settings.json"), os.MkdirAll(p, 0700)
}

func newSettings() Settings {
	steps := blank()
	steps[6].Prompt = "请根据提取的人物描述生成人物形象图，背景为纯白色。只生成图片。"
	steps[6].ViewsPrompt = "以对应人物形象图为唯一视觉参考，保持五官、发型、体型和服装一致，在纯白背景上从左至右排列正面、侧面、背面全身像，等高对齐。"
	steps[7].Prompt = "请根据提供的场景描述生成图片，严格保留描述中的风格、构图和环境细节。"
	steps[8].Prompt = "请根据道具提示词生成 3D 动漫风格的道具图，保留造型、材质和色彩，使用纯白背景。"
	return Settings{Apps: map[string]string{}, Recent: []string{}, Defaults: steps}
}

func settings() (Settings, error) {
	var s Settings
	p, e := config()
	if e != nil {
		return s, e
	}
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return newSettings(), nil
	}
	if e != nil {
		return s, e
	}
	if json.Unmarshal(b, &s) != nil || !s.valid() {
		return Settings{}, errInvalidSettings
	}
	return s, nil
}

func (s Settings) valid() bool {
	return len(s.Defaults) == len(dirs) && s.Apps != nil
}

var errInvalidSettings = errors.New("偏好配置损坏，请备份并重置偏好")

func (a *App) ResetBrokenSettings() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := settings(); !errors.Is(err, errInvalidSettings) || a.dir != "" {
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
	s, e := settings()
	a.mu.Unlock()
	if e != nil {
		return s, e
	}
	// App detection reads the system only, so it stays outside the chapter lock.
	s.Detected = detectApps()
	target := s.Apps["WorkBuddy"]
	if !installedApp(target) {
		target = s.Detected["WorkBuddy"]
	}
	s.WorkBuddyPrefillPath = workbuddyPrefillPath(target)
	return s, nil
}
func saveSettings(s Settings) error {
	s.Detected = nil
	s.WorkBuddyPrefillPath = ""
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
	if !s.valid() {
		return errors.New("偏好配置不完整")
	}
	s.Root = old.Root
	s.Recent = old.Recent
	return saveSettings(s)
}
func (a *App) Folder() (string, error) {
	return runtime.OpenDirectoryDialog(a.context(), runtime.OpenDialogOptions{CanCreateDirectories: true})
}
func (a *App) SelectApp() (string, error) {
	pattern := "*.app"
	if platform.GOOS == "windows" {
		pattern = "*.exe"
	}
	path, err := runtime.OpenFileDialog(a.context(), runtime.OpenDialogOptions{Filters: []runtime.FileFilter{{DisplayName: "Application", Pattern: pattern}}})
	if err == nil && path != "" && !installedApp(path) {
		return "", errors.New("请选择当前系统可用的应用程序")
	}
	return path, err
}
func (a *App) CloseProject() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.watch != nil {
		_ = a.watch.Close()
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
		_ = w.Close()
		return e
	}
	for _, dir := range dirs {
		path := filepath.Join(p, dir)
		if directory(path) {
			if e = w.Add(path); e != nil {
				_ = w.Close()
				return e
			}
		}
	}
	if a.watch != nil {
		_ = a.watch.Close()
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
				runtime.EventsEmit(a.context(), "updated", p)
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
