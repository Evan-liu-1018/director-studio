package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var dirs = []string{"00-original", "01-rewrite", "02-script", "03-characters", "04-scenes", "05-props", "06-portraits", "07-locations", "08-objects", "09-shots"}

func file(i int) string {
	ext := ".md"
	if i >= 3 {
		ext = ".json"
	}
	return dirs[i] + "/" + dirs[i][3:] + ext
}

type Step struct {
	Prompt, App, Approved string
	AppOverride           bool
}

func blank() []Step {
	s := make([]Step, 10)
	for i := range s {
		s[i].App = "Codex"
	}
	return s
}

type Project struct {
	Name  string
	Steps []Step
}
type View struct {
	Project
	Dir                 string
	Files, Text, Hashes []string
	Ready               int
	Images              map[string]string
	LinkedIDs           map[string]bool
	Restore             map[string]string
	Recovery            *Recovery
}

func write(r *os.Root, path string, b []byte) error {
	temp := fmt.Sprintf("%s.%d.tmp", path, time.Now().UnixNano())
	f, e := r.OpenFile(temp, os.O_WRONLY|os.O_EXCL|os.O_CREATE, 0600)
	if e != nil {
		return e
	}
	defer r.Remove(temp)
	_, e = f.Write(b)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return r.Rename(temp, path)
}
func put(r *os.Root, path string, data any) error {
	b, e := json.MarshalIndent(data, "", "  ")
	if e != nil {
		return e
	}
	return write(r, path, b)
}

const manifest = ".director/project.json"

func read(r *os.Root) (View, error) {
	v := View{Dir: r.Name(), Images: map[string]string{}}
	b, e := r.ReadFile(manifest)
	if e != nil {
		return v, e
	}
	if json.Unmarshal(b, &v.Project) != nil || len(v.Steps) != 10 {
		return v, errors.New("章节配置损坏，请检查章节目录")
	}
	for i := range dirs {
		path := file(i)
		b, e = r.ReadFile(path)
		if e != nil && !os.IsNotExist(e) {
			return v, e
		}
		v.Files = append(v.Files, path)
		v.Text = append(v.Text, string(b))
		h := sha256.New()
		h.Write(b)
		if i >= 6 && i <= 8 {
			for _, key := range imageKeys(v.Text[i-3], i) {
				info, err := r.Stat(key)
				if err == nil && info.Mode().IsRegular() {
					stamp := fmt.Sprint(info.ModTime().UnixNano(), info.Size())
					v.Images[key] = stamp
					fmt.Fprint(h, key, stamp)
				}
			}
		}
		digest := fmt.Sprintf("%x", h.Sum(nil))
		v.Hashes = append(v.Hashes, digest)
	}
	v.LinkedIDs = linkedAssets(v)
	e = inspectLinks(r, &v)
	v.updateReady()
	return v, e
}
func (v *View) updateReady() {
	v.Ready = 0
	for i, hash := range v.Hashes {
		if v.Steps[i].Approved != hash || v.Restore[file(i)] != "" {
			break
		}
		v.Ready++
	}
}
func newProject(name, source string, defaults []Step) Project {
	steps := blank()
	for i, s := range defaults {
		steps[i].App = s.App
	}
	steps[0].Approved = fmt.Sprintf("%x", sha256.Sum256([]byte(source)))
	return Project{name, steps}
}

func (v View) hasPrompt(i int) bool {
	if strings.TrimSpace(v.Steps[i].Prompt) != "" {
		return true
	}
	s, e := settings()
	return e == nil && i < len(s.Defaults) && strings.TrimSpace(s.Defaults[i].Prompt) != ""
}

func createChapter(path, source string, defaults []Step) error {
	if strings.TrimSpace(source) == "" || len(defaults) != len(dirs) {
		return errors.New("请填写章节原文")
	}
	temp, err := os.MkdirTemp(filepath.Dir(path), ".chapter-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	r, err := os.OpenRoot(temp)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, d := range append([]string{".director", ".director/tasks", ".director/history"}, dirs...) {
		if err = r.Mkdir(d, 0755); err != nil {
			return err
		}
	}
	if err = write(r, file(0), []byte(source)); err != nil {
		return err
	}
	if err = put(r, manifest, newProject(filepath.Base(path), source, defaults)); err != nil {
		return err
	}
	if err = r.Close(); err != nil {
		return err
	}
	if _, err = os.Lstat(path); !os.IsNotExist(err) {
		return errors.New("章节名称已存在，请换一个名字")
	}
	return os.Rename(temp, path)
}

func (a *App) Open(root, space, name, source string) (View, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var v View
	s, e := settings()
	if e != nil {
		return v, e
	}
	if root != s.Root {
		return v, errors.New("创作目录已变化，请重新打开应用")
	}
	if a.dir != "" || !validName(name) {
		return v, errors.New("请填写有效的章节名称")
	}
	var path string
	if source != "" {
		base, err := workspacePath(s, space)
		if err != nil {
			return v, err
		}
		path = filepath.Join(base, name)
		if e = createChapter(path, source, s.Defaults); e != nil {
			return v, e
		}
	} else {
		path, e = chapterPath(s, space, name)
		if e != nil {
			return v, e
		}
	}
	r, e := os.OpenRoot(path)
	if e != nil {
		return v, e
	}
	defer r.Close()
	v, e = read(r)
	if e != nil {
		return v, e
	}
	for i := 3; i <= 5; i++ {
		if v.Steps[i].Approved == v.Hashes[i] && assets(v.Text[i]) != nil {
			if _, err := r.Lstat(snapshot(i)); os.IsNotExist(err) {
				if e = write(r, snapshot(i), []byte(v.Text[i])); e != nil {
					return v, e
				}
			}
		}
	}
	if b, err := r.ReadFile(recoveryFile); err == nil {
		var draft Recovery
		if json.Unmarshal(b, &draft) == nil && draft.Stage >= 0 && draft.Stage < len(dirs) {
			v.Recovery = &draft
		}
	}
	recent := []string{path}
	for _, x := range s.Recent {
		if x != path && len(recent) < 12 {
			recent = append(recent, x)
		}
	}
	s.Recent = recent
	if e = saveSettings(s); e != nil {
		return v, e
	}
	return v, a.monitor(path)
}
func (a *App) Refresh() (View, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		return View{}, e
	}
	defer r.Close()
	return read(r)
}
func archive(r *os.Root, path string) error {
	b, e := r.ReadFile(path)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	return write(r, fmt.Sprintf(".director/history/%d-%s", time.Now().UnixNano(), filepath.Base(path)), b)
}
func (a *App) Save(old View, i int, content string, step Step, action string) (View, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		return View{}, e
	}
	defer r.Close()
	v, e := read(r)
	if e != nil {
		return v, e
	}
	if i < 0 || i >= 10 || old.Dir != v.Dir || len(old.Hashes) != 10 || len(old.Steps) != 10 || old.Hashes[i] != v.Hashes[i] || old.Steps[i] != v.Steps[i] {
		return v, errors.New("文件或配置已变化，请先保留草稿并刷新")
	}
	step.App = strings.TrimSpace(step.App)
	step.Prompt = strings.TrimSpace(step.Prompt)
	step.Approved = v.Steps[i].Approved
	if action != "config" {
		emptyImages := i >= 6 && i <= 8 && len(imageKeys(v.Text[i-3], i)) == 0
		skip := emptyImages && action == "confirm"
		if action != "draft" && (i > v.Ready || i > 0 && step.Prompt == "" && !skip) {
			return v, errors.New("请先确认前序阶段并填写提示词")
		}
		if action == "confirm" {
			if e = validate(r, v, i, content); e != nil {
				return v, e
			}
		}
		if i >= 3 && i <= 5 && (content != v.Text[i] || action == "confirm") {
			if e = protectAssetIDs(v, i, content); e != nil {
				return v, e
			}
		}
		if content != v.Text[i] {
			if e = archive(r, file(i)); e != nil {
				return v, e
			}
			if e = write(r, file(i), []byte(content)); e != nil {
				return v, e
			}
			v, e = read(r)
			if e != nil {
				return v, e
			}
		}
		if action == "confirm" {
			if v.Text[i] != content || i > v.Ready {
				return v, errors.New("内容已变更，请重新核对")
			}
			if i >= 3 && i <= 5 {
				if e = write(r, snapshot(i), []byte(content)); e != nil {
					return v, e
				}
			}
			step.Approved = v.Hashes[i]
		}
	}
	if step.Approved != v.Steps[i].Approved || v.Ready <= i || i > 0 && step.Prompt != v.Steps[i].Prompt {
		for j := i + 1; j < 10; j++ {
			v.Steps[j].Approved = ""
		}
		if action != "confirm" {
			step.Approved = ""
		}
	}
	v.Steps[i] = step
	if e = put(r, manifest, v.Project); e != nil {
		return v, e
	}
	v.updateReady()
	return v, nil
}
