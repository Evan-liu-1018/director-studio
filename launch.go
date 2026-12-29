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
	go c.Wait()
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
		return wr.ClipboardSetText(a.ctx, text)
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
	a.mu.Lock()
	defer a.mu.Unlock()
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		return false, e
	}
	defer r.Close()
	v, e := read(r)
	if e != nil {
		return false, e
	}
	if i < 1 || i > 9 || !v.Unlocked[i] || v.Hashes[i] != version {
		return false, errors.New("阶段尚未解锁或已变化，请刷新后重试")
	}
	if err := validateLaunchPrompt(v, i, targetImage); err != nil {
		return false, err
	}
	if v.Restore[file(i)] != "" {
		return false, errors.New("请先恢复已关联的资源 ID")
	}
	app := v.Steps[i].App
	name := dirs[i]
	if i >= 6 && i <= 8 {
		found := false
		for _, key := range imageKeys(v.Text[i-3], i) {
			if targetImage != "" && key != targetImage {
				continue
			}
			found = true
			if e = archive(r, key); e != nil {
				return false, e
			}
		}
		if !found {
			return false, errors.New("目标图片不存在")
		}
		if targetImage != "" {
			name += "-" + filepath.Base(targetImage)
		}
	} else if e = archive(r, file(i)); e != nil {
		return false, e
	}
	path := fmt.Sprintf(".director/tasks/%s-%d.md", name, time.Now().UnixNano())
	if e = write(r, path, []byte(task)); e != nil {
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
		link := "codex://new?path=" + url.QueryEscape(a.dir) + "&prompt=" + url.QueryEscape(content)
		if openLink("", strings.ReplaceAll(link, "+", "%20")) {
			return true, nil
		}
	}
	s, e := settings()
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
	if doubaoPrefillPath(target) != "" {
		link := "doubao://flow/chat/chat_page?open_new_conversation=1&input_text=" + strings.ReplaceAll(url.QueryEscape(task), "+", "%20")
		if openLink(target, link) {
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
