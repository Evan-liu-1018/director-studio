package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const recoveryFile = ".director/recovery.json"

type Recovery struct {
	Stage       int
	Hash        string
	Draft       *string
	Prompt      *string
	ViewsPrompt *string
	AppOverride *string
}

func (a *App) UpdateRecovery(dir string, draft Recovery) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if dir != a.dir || dir == "" {
		return errors.New("章节已切换，无法更新恢复草稿")
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer r.Close()
	if draft.Stage == -1 {
		err = r.Remove(recoveryFile)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if draft.Stage < 0 || draft.Stage >= len(dirs) {
		return errors.New("草稿阶段无效")
	}
	return put(r, recoveryFile, draft)
}

type History struct {
	Count int
	Bytes int64
}

var backupName = regexp.MustCompile(`^[0-9]{19}-([a-z0-9-]+\.png|original\.md|rewrite\.md|script\.md|characters\.json|scenes\.json|props\.json|portraits\.json|locations\.json|objects\.json|shots\.json)$`)
var taskName = regexp.MustCompile(`^0[1-9]-[a-z]+(-[a-z0-9-]+\.png)?-[0-9]{19}\.md$`)

func (a *App) ChapterHistory(dir string, clear bool, includeTasks bool) (History, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var result History
	if dir != a.dir || dir == "" {
		return result, errors.New("章节已切换，请重试")
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return result, err
	}
	defer r.Close()
	for _, folder := range []string{".director/history", ".director/tasks"} {
		pattern := backupName
		if strings.HasSuffix(folder, "tasks") {
			if !includeTasks {
				continue
			}
			pattern = taskName
		}
		info, err := r.Lstat(folder)
		if err != nil || !info.IsDir() {
			return result, errors.New("无法核对历史目录")
		}
		f, err := r.Open(folder)
		if err != nil {
			return result, err
		}
		entries, err := f.ReadDir(-1)
		f.Close()
		if err != nil {
			return result, err
		}
		for _, entry := range entries {
			if !pattern.MatchString(entry.Name()) {
				continue
			}
			path := filepath.Join(folder, entry.Name())
			info, err := r.Lstat(path)
			if err != nil {
				return result, err
			}
			if !info.Mode().IsRegular() {
				continue
			}
			if clear {
				if err = r.Remove(path); err != nil {
					return result, fmt.Errorf("清理中断，请重新核对历史记录：%w", err)
				}
			}
			result.Count++
			result.Bytes += info.Size()
		}
	}
	return result, nil
}
