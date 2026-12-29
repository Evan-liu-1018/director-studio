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

type Step struct{ Prompt, App, Approved string }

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
		return v, errors.New("Invalid workspace")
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
		if v.Ready == i && v.Steps[i].Approved == digest {
			v.Ready++
		}
	}
	return v, nil
}
func (a *App) Open(path, name, source string) (View, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var v View
	s, e := settings()
	if e != nil {
		return v, e
	}
	if !filepath.IsAbs(path) {
		return v, errors.New("Choose an absolute folder")
	}
	r, e := os.OpenRoot(path)
	if e != nil {
		return v, e
	}
	defer r.Close()
	if source != "" {
		list, e := os.ReadDir(path)
		if e != nil {
			return v, e
		}
		for _, item := range list {
			if item.Name() != ".DS_Store" {
				return v, errors.New("Choose an empty directory")
			}
		}
		if strings.TrimSpace(source) == "" || len(s.Defaults) != 10 {
			return v, errors.New("Missing input or defaults")
		}
		for _, d := range append([]string{".director", ".director/tasks", ".director/history"}, dirs...) {
			if e = r.Mkdir(d, 0755); e != nil {
				return v, e
			}
		}
		if e = write(r, file(0), []byte(source)); e != nil {
			return v, e
		}
		s.Defaults[0].Approved = fmt.Sprintf("%x", sha256.Sum256([]byte(source)))
		if e = put(r, manifest, Project{name, s.Defaults}); e != nil {
			return v, e
		}
		s.Defaults[0].Approved = ""
	}
	v, e = read(r)
	if e != nil {
		return v, e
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
		return v, errors.New("Workspace changed. Reload before saving")
	}
	step.App = strings.TrimSpace(step.App)
	step.Prompt = strings.TrimSpace(step.Prompt)
	step.Approved = v.Steps[i].Approved
	if action != "config" {
		if i > v.Ready || i > 0 && step.Prompt == "" {
			return v, errors.New("Confirm previous steps and set a prompt first")
		}
		if action == "confirm" {
			if e = validate(r, v, i, content); e != nil {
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
			step.Approved = v.Hashes[i]
		}
	}
	if step.Approved != v.Steps[i].Approved || v.Ready <= i || i > 0 && (step.Prompt == "" || step.Prompt != v.Steps[i].Prompt) {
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
	return read(r)
}
