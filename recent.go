package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
)

func (a *App) RemoveRecent(path string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := settings()
	if err != nil {
		return err
	}
	s.Recent = slices.DeleteFunc(s.Recent, func(p string) bool { return path == p })
	return saveSettings(s)
}

// isRealDir reports whether path is a directory that is not a symbolic link.
func isRealDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func validateTrashTarget(path string) error {
	invalid := errors.New("无法确认章节目录，未删除文件")
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.Dir(path) == path {
		return invalid
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return invalid
	}
	if home, err := os.UserHomeDir(); err == nil {
		if userDir, err := os.Stat(home); err == nil && os.SameFile(info, userDir) {
			return invalid
		}
	}
	r, err := os.OpenRoot(path)
	if err != nil {
		return invalid
	}
	defer closeQuietly(r)
	for _, name := range []string{".director", manifest, file(0)} {
		entry, err := r.Lstat(name)
		if err != nil || entry.Mode()&os.ModeSymlink != 0 || (name != ".director" && !entry.Mode().IsRegular()) {
			return invalid
		}
	}
	var project Project
	data, err := r.ReadFile(manifest)
	if err != nil || json.Unmarshal(data, &project) != nil || len(project.Steps) != len(dirs) {
		return invalid
	}
	current, err := os.Lstat(path)
	if err != nil || !os.SameFile(info, current) {
		return invalid
	}
	return nil
}

func moveToTrash(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("/usr/bin/osascript", "-e", `on run argv
	set targetFolder to POSIX file (item 1 of argv) as alias
	tell application "Finder" to delete targetFolder
end run`, path).Run()
	case "windows":
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName Microsoft.VisualBasic
[Microsoft.VisualBasic.FileIO.FileSystem]::DeleteDirectory($env:DIRECTOR_TRASH_PATH, 'OnlyErrorDialogs', 'SendToRecycleBin', 'ThrowException')`)
		cmd.Env = append(os.Environ(), "DIRECTOR_TRASH_PATH="+path)
		return cmd.Run()
	default:
		return errors.New("当前系统不支持移入回收站")
	}
}
