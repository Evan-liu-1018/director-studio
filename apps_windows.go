package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func protocolApp(scheme string) string {
	key, err := registry.OpenKey(registry.CLASSES_ROOT, scheme+`\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer closeQuietly(key)
	command, kind, err := key.GetStringValue("")
	if err != nil {
		return ""
	}
	if kind == registry.EXPAND_SZ {
		command, err = registry.ExpandString(command)
		if err != nil {
			return ""
		}
	}
	args, err := windows.DecomposeCommandLine(command)
	if err != nil || len(args) == 0 || !strings.EqualFold(filepath.Base(args[0]), scheme+".exe") || !installedApp(args[0]) {
		return ""
	}
	return args[0]
}

func detectApps() map[string]string {
	found := make(map[string]string)
	roots := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		roots = append(roots, filepath.Join(local, "Programs"), local)
	}
	for name, base := range map[string]string{"Codex": "Codex", "豆包": "Doubao", "WorkBuddy": "WorkBuddy"} {
		if path := protocolApp(strings.ToLower(base)); path != "" {
			found[name] = path
			continue
		}
		for _, root := range roots {
			path := filepath.Join(root, base, base+".exe")
			if installedApp(path) {
				found[name] = path
				break
			}
		}
	}
	return found
}

func workbuddyPrefillPath(target string) string {
	if target != "" && strings.EqualFold(protocolApp("workbuddy"), target) {
		return target
	}
	return ""
}
func openLink(target, link string) bool {
	if len(link) > 30000 {
		return false
	}
	uri, err := windows.UTF16PtrFromString(link)
	return err == nil && windows.ShellExecute(0, nil, uri, nil, nil, windows.SW_SHOWNORMAL) == nil
}
