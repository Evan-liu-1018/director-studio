//go:build !windows

package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func openLink(target, link string) bool {
	if runtime.GOOS != "darwin" || len(link) >= 120000 {
		return false
	}
	if target != "" {
		return exec.Command("/usr/bin/open", "-a", target, link).Run() == nil
	}
	return exec.Command("/usr/bin/open", link).Run() == nil
}

// Confirm through Info.plist that the app declares the workbuddy scheme, so open -a cannot hand the URL to an app that never registered it.
func workbuddyPrefillPath(target string) string {
	if runtime.GOOS != "darwin" || !strings.EqualFold(filepath.Base(target), "WorkBuddy.app") {
		return ""
	}
	data, err := exec.Command("/usr/bin/plutil", "-extract", "CFBundleURLTypes", "json", "-o", "-", filepath.Join(target, "Contents", "Info.plist")).Output()
	var types []struct{ CFBundleURLSchemes []string }
	if err != nil || json.Unmarshal(data, &types) != nil {
		return ""
	}
	for _, entry := range types {
		for _, scheme := range entry.CFBundleURLSchemes {
			if strings.EqualFold(scheme, "workbuddy") {
				return target
			}
		}
	}
	return ""
}
