package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const marker = ".director-workspace"

type Workspace struct {
	Name     string
	Chapters []string
	Next     string
}

func validName(name string) bool {
	return name != "" && name == strings.TrimSpace(name) && !strings.HasPrefix(name, ".") && !strings.HasSuffix(name, ".") && filepath.IsLocal(name) && !strings.ContainsAny(name, "/\\:*?\"<>|") && !strings.ContainsFunc(name, func(r rune) bool { return r < 32 })
}

func regular(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

func directory(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

func workspacePath(s Settings, name string) (string, error) {
	path := filepath.Join(s.Root, name)
	if !filepath.IsAbs(s.Root) || !validName(name) || !directory(path) || !regular(filepath.Join(path, marker)) {
		return "", errors.New("找不到工作区，请检查创作目录")
	}
	return path, nil
}

func chapterPath(s Settings, space, chapter string) (string, error) {
	base, err := workspacePath(s, space)
	if err != nil {
		return "", err
	}
	path := filepath.Join(base, chapter)
	if !validName(chapter) || !directory(path) || !regular(filepath.Join(path, manifest)) {
		return "", errors.New("找不到章节，请检查章节目录")
	}
	return path, nil
}

func (a *App) SetRoot(path string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := settings()
	if err != nil {
		return err
	}
	if a.dir != "" || !filepath.IsAbs(path) || !directory(path) {
		return errors.New("请在首页选择有效的创作目录")
	}
	if _, err = os.ReadDir(path); err != nil {
		return err
	}
	if s.Root != path {
		s.Root = path
		s.Recent = []string{}
	}
	return saveSettings(s)
}

func chapterNumber(name string) int {
	if !strings.HasPrefix(name, "第") || !strings.HasSuffix(name, "章") {
		return 0
	}
	n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimPrefix(name, "第"), "章"), 10, 32)
	if err != nil {
		return 0
	}
	return int(n)
}

// Retain the highest chapter number after renaming or deleting a chapter.
func lastNumber(base string) (int, error) {
	b, err := os.ReadFile(filepath.Join(base, marker))
	if err != nil {
		return 0, err
	}
	return chapterNumber(string(b)), nil
}
func rememberNumber(path string) error {
	base, name := filepath.Dir(path), filepath.Base(path)
	last, err := lastNumber(base)
	if err != nil || chapterNumber(name) <= last {
		return err
	}
	r, err := os.OpenRoot(base)
	if err != nil {
		return err
	}
	defer closeQuietly(r)
	return write(r, marker, []byte(name))
}

func (a *App) Library() ([]Workspace, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := settings()
	if err != nil {
		return nil, err
	}
	spaces := []Workspace{}
	if s.Root == "" {
		return spaces, nil
	}
	entries, err := os.ReadDir(s.Root)
	if err != nil {
		return nil, err
	}
	for _, item := range entries {
		if !item.IsDir() {
			continue
		}
		base, err := workspacePath(s, item.Name())
		if err != nil {
			continue
		}
		children, err := os.ReadDir(base)
		if err != nil {
			// Degrade instead of hiding the workspace: keep it listed with no chapters.
			children = nil
		}
		w := Workspace{Name: item.Name(), Chapters: []string{}}
		for _, child := range children {
			if child.IsDir() && validName(child.Name()) && regular(filepath.Join(base, child.Name(), manifest)) {
				w.Chapters = append(w.Chapters, child.Name())
			}
		}
		last, err := lastNumber(base)
		if err != nil {
			last = 0
		}
		for _, chapter := range w.Chapters {
			last = max(last, chapterNumber(chapter))
		}
		for n := last + 1; ; n++ {
			w.Next = fmt.Sprintf("第%d章", n)
			_, err = os.Lstat(filepath.Join(base, w.Next))
			if os.IsNotExist(err) {
				break
			}
			if err != nil {
				// Keep the current candidate rather than dropping the workspace.
				break
			}
		}
		spaces = append(spaces, w)
	}
	return spaces, nil
}

// An empty space creates a workspace. An empty chapter renames the workspace.
func (a *App) NameFolder(root, space, chapter, name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := settings()
	if err != nil {
		return err
	}
	if root != s.Root {
		return errors.New("创作目录已变化，请重新打开应用")
	}
	if a.dir != "" || !directory(s.Root) || !validName(name) {
		return errors.New("请填写有效名称，不能含路径分隔符或特殊字符")
	}
	if space == "" {
		path := filepath.Join(s.Root, name)
		if err = os.Mkdir(path, 0755); err != nil {
			if os.IsExist(err) {
				return errors.New("工作区名称已被占用，请换一个名字")
			}
			return err
		}
		if err = os.WriteFile(filepath.Join(path, marker), nil, 0600); err != nil {
			// Best-effort rollback: the write error is what the caller needs to see.
			_ = os.Remove(path)
			return err
		}
		return nil
	}
	var old string
	if chapter == "" {
		old, err = workspacePath(s, space)
	} else {
		old, err = chapterPath(s, space, chapter)
	}
	if err != nil {
		return err
	}
	dest := filepath.Join(filepath.Dir(old), name)
	if old == dest {
		return nil
	}
	if _, err = os.Lstat(dest); !os.IsNotExist(err) {
		return errors.New("名称已被占用，请换一个名字")
	}
	if chapter != "" {
		if err = rememberNumber(old); err != nil {
			return err
		}
	}
	if err = os.Rename(old, dest); err != nil {
		return err
	}
	if chapter != "" {
		r, e := os.OpenRoot(dest)
		if e == nil {
			var v View
			v, e = read(r)
			if e == nil {
				v.Name = name
				e = put(r, manifest, v.Project)
			}
			closeQuietly(r)
		}
		if e != nil {
			return errors.Join(e, os.Rename(dest, old))
		}
	}
	for i, p := range s.Recent {
		if p == old || filepath.Dir(p) == old {
			s.Recent[i] = dest + strings.TrimPrefix(p, old)
		}
	}
	return saveSettings(s)
}

func (a *App) TrashChapter(root, space, chapter string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := settings()
	if err != nil {
		return err
	}
	if root != s.Root {
		return errors.New("创作目录已变化，请重新打开应用")
	}
	p, err := chapterPath(s, space, chapter)
	if err != nil {
		return err
	}
	if a.dir != "" {
		return errors.New("请先返回工作区")
	}
	if err = validateTrashTarget(p); err != nil {
		return err
	}
	if err = rememberNumber(p); err != nil {
		return err
	}
	return trashFolder(s, p, false)
}

func (a *App) TrashWorkspace(root, space string, chapters []string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.dir != "" {
		return errors.New("请先返回工作区")
	}
	s, err := settings()
	if err != nil {
		return err
	}
	if root != s.Root {
		return errors.New("创作目录已变化，请重新打开应用")
	}
	path, err := workspacePath(s, space)
	if err != nil {
		return err
	}
	rootInfo, err := os.Lstat(path)
	if err != nil || !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return errors.New("无法确认工作区目录，未删除文件")
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	var found []string
	for _, entry := range entries {
		if entry.Name() == marker || (entry.Name() == ".DS_Store" && entry.Type().IsRegular()) {
			continue
		}
		child, err := chapterPath(s, space, entry.Name())
		if err != nil || validateTrashTarget(child) != nil {
			return fmt.Errorf("工作区包含额外文件或无法验证的章节「%s」，请先在文件夹中核对并移出", entry.Name())
		}
		found = append(found, entry.Name())
	}
	if !slices.Equal(found, chapters) {
		return errors.New("章节列表已变化，请重新打开应用后核对")
	}
	now, err := os.Lstat(path)
	if err != nil || !os.SameFile(rootInfo, now) {
		return errors.New("无法确认工作区目录，未删除文件")
	}
	return trashFolder(s, path, true)
}

func trashFolder(s Settings, p string, workspace bool) error {
	// Re-check right before deleting to narrow the window between validation and the system call.
	if !isRealDir(p) {
		if workspace {
			return errors.New("无法确认工作区目录，未删除文件")
		}
		return errors.New("无法确认章节目录，未删除文件")
	}
	if err := moveToTrash(p); err != nil {
		return errors.New("移入回收站失败，请检查文件占用和系统权限")
	}
	s.Recent = slices.DeleteFunc(s.Recent, func(path string) bool {
		if workspace {
			return filepath.Dir(path) == p
		}
		return path == p
	})
	if err := saveSettings(s); err != nil {
		return errors.New("已移入回收站，但最近记录更新失败，请重新打开应用")
	}
	return nil
}
