package main

import (
	"errors"
	"fmt"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func start(path string, args ...string) error {
	c := exec.Command(path, args...)
	if e := c.Start(); e != nil {
		return e
	}
	// Reap the child so it never lingers as a zombie; the app has nothing to do with its exit status.
	go func() { _ = c.Wait() }()
	return nil
}
func (a *App) Reveal() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.dir == "" {
		return errors.New("尚未打开章节")
	}
	if runtime.GOOS == "darwin" {
		return start("/usr/bin/open", a.dir)
	}
	return start("explorer.exe", a.dir)
}

func (a *App) Copy(text string) error {
	if runtime.GOOS != "darwin" {
		return wr.ClipboardSetText(a.context(), text)
	}

	// Finder launches may lack the UTF-8 locale used by pbcopy and pbpaste.
	env := append(os.Environ(), "LC_ALL=en_US.UTF-8")
	write := exec.Command("/usr/bin/pbcopy")
	write.Env = env
	write.Stdin = strings.NewReader(text)
	if err := write.Run(); err != nil {
		return fmt.Errorf("写入剪贴板失败：%w", err)
	}
	read := exec.Command("/usr/bin/pbpaste")
	read.Env = env
	copied, err := read.Output()
	if err != nil {
		return fmt.Errorf("无法确认剪贴板内容：%w", err)
	}
	if string(copied) != text {
		return errors.New("剪贴板内容与复制的文字不一致，请重试")
	}
	return nil
}

func validateLaunchPrompt(v View, i int, target string) error {
	step := v.Steps[i]
	views := i == 6 && strings.HasSuffix(target, "-views.png")
	if !views && strings.TrimSpace(step.Prompt) == "" {
		return errors.New("请先填写创作提示词")
	}
	if i == 6 && (views || target == "") && strings.TrimSpace(step.ViewsPrompt) == "" {
		return errors.New("请先填写三视图提示词")
	}
	if views && v.Images[strings.TrimSuffix(target, "-views.png")+".png"] == "" {
		return errors.New("请先生成或导入该人物的形象图")
	}
	return nil
}

func (a *App) Launch(i int, task, version, targetImage string) (bool, error) {
	// prepareLaunch may panic on unexpected state; keep the unlock deferred so the app never deadlocks.
	var app, path, dir string
	var e error
	func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		app, path, e = a.prepareLaunch(i, task, version, targetImage)
		dir = a.dir
	}()
	if e != nil {
		return false, e
	}
	content := task
	if app == "Codex" {
		content = "Read " + path + " in this workspace and follow its instructions."
	}
	if e = a.Copy(content); e != nil {
		return false, e
	}
	if app == "Codex" {
		link := "codex://new?path=" + escapeQuery(dir) + "&prompt=" + escapeQuery(content)
		if openLink("", link) {
			return true, nil
		}
	}
	// Reading the preferences file under the lock avoids racing Configure's rename on Windows.
	var s Settings
	func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		s, e = settings()
	}()
	if e != nil {
		return false, e
	}
	target := s.Apps[app]
	if !installedApp(target) {
		target = detectApps()[app]
	}
	if !installedApp(target) {
		if app == "Codex" {
			return false, errors.New("无法打开 Codex。指令已复制，请在 Codex 中打开本章目录后粘贴")
		}
		return false, fmt.Errorf("未找到 %s，任务已复制。请在偏好设置中重新检测或选择应用", app)
	}
	if workbuddyPrefillPath(target) != "" {
		if openLink(target, workbuddyLink("请读取 "+path+" 并按照其中的要求执行。", dir)) {
			return true, nil
		}
	}
	if runtime.GOOS == "darwin" {
		e = exec.Command("/usr/bin/open", target).Run()
	} else {
		e = start(target)
	}
	if e != nil {
		return false, fmt.Errorf("无法打开 %s，已复制到剪贴板，请手动打开并粘贴", app)
	}
	return false, nil
}

// prepareLaunch keeps every read and write of the chapter inside the caller's lock.
func (a *App) prepareLaunch(i int, task, version, targetImage string) (app, path string, e error) {
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		return "", "", e
	}
	defer closeQuietly(r)
	v, e := read(r)
	if e != nil {
		return "", "", e
	}
	if i < 1 || i > 9 || !v.Unlocked[i] || v.Hashes[i] != version {
		return "", "", errors.New("阶段尚未解锁或已变化，请刷新后重试")
	}
	if err := validateLaunchPrompt(v, i, targetImage); err != nil {
		return "", "", err
	}
	if pendingRestore(v, i) {
		return "", "", errors.New("请先恢复已关联的资源 ID")
	}
	app = v.Steps[i].App
	name := dirs[i]
	if i >= 6 && i <= 8 {
		found := false
		for _, key := range imageKeys(v.Text[i-3], i) {
			if targetImage != "" && key != targetImage {
				continue
			}
			found = true
			if e = archive(r, key); e != nil {
				return "", "", e
			}
		}
		if !found {
			return "", "", errors.New("目标图片不存在")
		}
		if targetImage != "" {
			name += "-" + filepath.Base(targetImage)
		}
	} else if e = archive(r, file(i)); e != nil {
		return "", "", e
	}
	path = fmt.Sprintf(".director/tasks/%s-%d.md", name, time.Now().UnixNano())
	if e = write(r, path, []byte(task)); e != nil {
		return "", "", e
	}
	return app, path, nil
}

// A missing linked ID blocks the catalogs it feeds as well as the stages generated from them.
// Defensive: stages 6-9 are already locked while a catalog awaits restore, because Confirmed
// requires an empty Restore entry; keep the mapping explicit for direct callers.
func pendingRestore(v View, i int) bool {
	switch {
	case i >= 3 && i <= 5:
		return v.Restore[file(i)] != ""
	case i >= 6 && i <= 8:
		return v.Restore[file(i-3)] != ""
	case i == 9:
		return v.Restore[file(3)] != "" || v.Restore[file(4)] != "" || v.Restore[file(5)] != ""
	}
	return false
}

func escapeQuery(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func workbuddyLink(prompt, cwd string) string {
	link := "workbuddy://task?action=start&prompt=" + escapeQuery(prompt)
	if cwd != "" {
		link += "&cwd=" + escapeQuery(cwd)
	}
	return link
}

func installedApp(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	switch runtime.GOOS {
	case "darwin":
		return info.IsDir() && strings.EqualFold(filepath.Ext(path), ".app")
	case "windows":
		return info.Mode().IsRegular() && strings.EqualFold(filepath.Ext(path), ".exe")
	}
	return false
}
