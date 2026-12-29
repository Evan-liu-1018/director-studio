//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func detectApps() map[string]string {
	found := make(map[string]string)
	if runtime.GOOS == "darwin" {
		roots := []string{"/Applications"}
		if home, err := os.UserHomeDir(); err == nil {
			roots = append(roots, filepath.Join(home, "Applications"))
		}
		for _, root := range roots {
			for _, app := range []struct{ name, file, bundle string }{
				{"Codex", "Codex.app", "com.openai.codex"},
				{"Codex", "ChatGPT.app", "com.openai.codex"},
				{"豆包", "Doubao.app", "com.bot.pc.doubao"},
				{"WorkBuddy", "WorkBuddy.app", "com.tencent.workbuddy.mac"},
			} {
				if found[app.name] != "" {
					continue
				}
				path := filepath.Join(root, app.file)
				plist := filepath.Join(path, "Contents", "Info.plist")
				if _, e := os.Stat(plist); e != nil {
					continue
				}
				id, e := exec.Command("/usr/bin/plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", plist).Output()
				if e == nil && strings.TrimSpace(string(id)) == app.bundle {
					found[app.name] = path
				}
			}
		}

	}
	return found
}
