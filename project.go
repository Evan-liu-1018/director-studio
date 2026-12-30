package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var dirs = []string{"00-original", "01-rewrite", "02-script", "03-characters", "04-scenes", "05-props", "06-portraits", "07-locations", "08-objects", "09-shots"}

const preparationCount = 6

func file(i int) string {
	if i >= 6 && i <= 8 {
		return dirs[i] + "/"
	}
	ext := ".md"
	if i >= 3 {
		ext = ".json"
	}
	return dirs[i] + "/" + dirs[i][3:] + ext
}

type Step struct {
	Prompt, App string
	Approved    string `json:"Approved,omitempty"`
	ViewsPrompt string
	AppOverride bool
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
	Unlocked, Confirmed []bool
	Images              map[string]string
	LinkedIDs           map[string]map[string]bool
	Restore             map[string]string
	Recovery            *Recovery
}

// closeQuietly releases a directory or file handle whose Close error cannot change the outcome:
// reads have already returned their data and writes go through write, which syncs and closes the
// file before renaming. Releasing the descriptor is all that is left, so the error is dropped.
func closeQuietly(c io.Closer) {
	_ = c.Close()
}

func write(r *os.Root, path string, b []byte) error {
	temp := fmt.Sprintf("%s.%d.tmp", path, time.Now().UnixNano())
	f, e := r.OpenFile(temp, os.O_WRONLY|os.O_EXCL|os.O_CREATE, 0600)
	if e != nil {
		return e
	}
	// Best-effort cleanup: the temporary file is gone on success and the caller gets the real error.
	defer func() { _ = r.Remove(temp) }()
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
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
		var content []byte
		if i < preparationCount || i == 9 {
			content, e = r.ReadFile(path)
			if e != nil && !os.IsNotExist(e) {
				return v, e
			}
		}
		v.Files = append(v.Files, path)
		v.Text = append(v.Text, string(content))
		h := sha256.New()
		h.Write(content)
		if i >= 6 && i <= 8 {
			for _, key := range imageKeys(v.Text[i-3], i) {
				info, err := r.Stat(key)
				if err == nil && info.Mode().IsRegular() {
					stamp := fmt.Sprint(info.ModTime().UnixNano(), info.Size())
					v.Images[key] = stamp
					// hash.Hash never fails, so the digest cannot depend on the write result.
					_, _ = fmt.Fprint(h, key, stamp)
				}
			}
		}
		digest := fmt.Sprintf("%x", h.Sum(nil))
		v.Hashes = append(v.Hashes, digest)
	}
	e = inspectLinks(r, &v)
	v.updateProgress()
	return v, e
}

// Dependencies precede their consumers, so one pass covers indirect changes.
var prerequisites = [][]int{
	0: nil,
	1: {0},
	2: {1},
	3: {2},
	4: {2},
	5: {2},
	6: {3},
	7: {4},
	8: {5},
	9: {2, 3, 4, 5},
}

func (v *View) updateProgress() {
	v.Unlocked = make([]bool, len(dirs))
	v.Confirmed = make([]bool, preparationCount)
	for i, deps := range prerequisites {
		v.Unlocked[i] = true
		for _, dep := range deps {
			if !v.Confirmed[dep] {
				v.Unlocked[i] = false
				break
			}
		}
		if i < preparationCount {
			confirmed := v.Unlocked[i] && v.Steps[i].Approved == v.Hashes[i] && v.Restore[file(i)] == ""
			// Older approvals predate the character and prop prompt requirements.
			if confirmed && (i == 3 || i == 5) {
				confirmed = validateImagePrompts(i, v.Text[i], assets(v.Text[i])) == nil
			}
			v.Confirmed[i] = confirmed
		}
	}
}

func (v *View) invalidateDependents(i int) {
	changed := make([]bool, preparationCount)
	changed[i] = true
	for j := i + 1; j < preparationCount; j++ {
		for _, dep := range prerequisites[j] {
			if changed[dep] {
				v.Steps[j].Approved = ""
				changed[j] = true
				break
			}
		}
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
	// Best-effort cleanup: on success the directory was already renamed away.
	defer func() { _ = os.RemoveAll(temp) }()
	r, err := os.OpenRoot(temp)
	if err != nil {
		return err
	}
	defer closeQuietly(r)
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

func openChapter(r *os.Root) (View, error) {
	v, err := read(r)
	if err != nil {
		return v, err
	}
	// Only backfill snapshots from unchanged approvals, never from external drafts.
	created := false
	for i := 3; i <= 5; i++ {
		if v.Steps[i].Approved != v.Hashes[i] || assets(v.Text[i]) == nil {
			continue
		}
		if _, err := r.Lstat(snapshot(i)); os.IsNotExist(err) {
			if err := write(r, snapshot(i), []byte(v.Text[i])); err != nil {
				return v, err
			}
			created = true
		} else if err != nil {
			return v, err
		}
	}
	if created {
		return read(r)
	}
	return v, nil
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
	defer closeQuietly(r)
	v, e = openChapter(r)
	if e != nil {
		return v, e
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
	defer closeQuietly(r)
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
	defer closeQuietly(r)
	v, e := read(r)
	if e != nil {
		return v, e
	}
	if i < 0 || i >= 10 || old.Dir != v.Dir || len(old.Hashes) != 10 || len(old.Steps) != 10 || old.Hashes[i] != v.Hashes[i] || old.Steps[i] != v.Steps[i] {
		return v, errors.New("文件或配置已变化，请先保留草稿并刷新")
	}
	switch action {
	case "config", "draft", "confirm", "launch":
	default:
		return v, errors.New("未知的保存操作")
	}
	step.App = strings.TrimSpace(step.App)
	step.Prompt = strings.TrimSpace(step.Prompt)
	step.ViewsPrompt = strings.TrimSpace(step.ViewsPrompt)
	if action == "confirm" && i >= preparationCount {
		return v, errors.New("仅章节准备阶段可确认")
	}
	step.Approved = ""
	if i < preparationCount {
		step.Approved = v.Steps[i].Approved
	}
	if action != "config" {
		hasPrompt := step.Prompt != "" || (action == "launch" && i == 6 && step.ViewsPrompt != "")
		if action != "draft" && (!v.Unlocked[i] || i > 0 && !hasPrompt) {
			return v, errors.New("请先确认前序阶段并填写提示词")
		}
		if action == "confirm" {
			if e = validate(v, i, content); e != nil {
				return v, e
			}
		}
		if i >= 3 && i <= 5 && (content != v.Text[i] || action == "confirm") {
			if e = protectAssetIDs(v, i, content); e != nil {
				return v, e
			}
		}
		if (i < preparationCount || i == 9) && content != v.Text[i] {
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
			if v.Text[i] != content || !v.Unlocked[i] {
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
	if i < preparationCount && (step.Approved != v.Steps[i].Approved || !v.Confirmed[i]) {
		v.invalidateDependents(i)
		if action != "confirm" {
			step.Approved = ""
		}
	}
	v.Steps[i] = step
	if e = put(r, manifest, v.Project); e != nil {
		return v, e
	}
	v.updateProgress()
	return v, nil
}
