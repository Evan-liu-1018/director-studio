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

// A successful open -a can still land on a Chromium error page for an unregistered scheme.
func doubaoPrefillPath(target string) string {
	if runtime.GOOS != "darwin" || !strings.EqualFold(filepath.Base(target), "Doubao.app") {
		return ""
	}
	data, err := exec.Command("/usr/bin/plutil", "-extract", "CFBundleURLTypes", "json", "-o", "-", filepath.Join(target, "Contents", "Info.plist")).Output()
	var types []struct{ CFBundleURLSchemes []string }
	if err != nil || json.Unmarshal(data, &types) != nil {
		return ""
	}
	for _, entry := range types {
		for _, scheme := range entry.CFBundleURLSchemes {
			if strings.EqualFold(scheme, "doubao") {
				return target
			}
		}
	}
	return ""
}
