package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/image/draw"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"regexp"
	"strings"
	"time"
)

type Asset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Origin      string `json:"origin,omitempty"`
}
type Shot struct {
	ID      string  `json:"id"`
	Seconds float64 `json:"seconds"`
	Frame   string  `json:"frame"`
	Prompt  string  `json:"prompt"`
}

var validID = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")
var reserved = regexp.MustCompile("^(con|prn|aux|nul|com[0-9]|lpt[0-9])$")
var decoders = make(chan struct{}, 2)
var ref = regexp.MustCompile(`@\{([a-z][a-z0-9-]*)(:views)?\}`)

func assets(text string) []Asset {
	var list []Asset
	if json.Unmarshal([]byte(text), &list) != nil {
		return nil
	}
	return list
}
func keys(i int, id string) []string {
	p := dirs[i] + "/" + id
	if i == 6 {
		return []string{p + ".png", p + "-views.png"}
	}
	return []string{p + ".png"}
}
func imageKeys(text string, i int) []string {
	var out []string
	for _, item := range assets(text) {
		if validID.MatchString(item.ID) {
			out = append(out, keys(i, item.ID)...)
		}
	}
	return out
}
func available(v View) map[string]string {
	m := map[string]string{}
	for i := 3; i <= 5; i++ {
		for _, item := range assets(v.Text[i]) {
			if !validID.MatchString(item.ID) {
				continue
			}
			p := keys(i+3, item.ID)
			m["@{"+item.ID+"}"] = p[0]
			if i == 3 {
				m["@{"+item.ID+":views}"] = p[1]
			}
		}
	}
	return m
}
func references(s string, lookup map[string]string) (string, []string, error) {
	var paths []string
	indices := map[string]int{}
	var err error
	prompt := ref.ReplaceAllStringFunc(s, func(token string) string {
		path, ok := lookup[token]
		if !ok {
			err = fmt.Errorf("找不到引用的资源 %s", token)
			return token
		}
		if indices[path] == 0 {
			paths = append(paths, path)
			indices[path] = len(paths)
		}
		return fmt.Sprintf("@图片%d", indices[path])
	})
	if strings.Contains(prompt, "@{") {
		err = errors.New("资源标签格式错误或资源不存在")
	}
	return prompt, paths, err
}
func validate(r *os.Root, v View, i int, text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("请先填写本阶段的创作结果")
	}
	if i <= 2 {
		return nil
	}
	ids := map[string]bool{}
	if i <= 5 {
		for j := 3; j < i; j++ {
			for _, x := range assets(v.Text[j]) {
				ids[x.ID] = true
			}
		}
		list := assets(text)
		if list == nil {
			return errors.New("请检查资源列表，应为 JSON 数组")
		}
		for _, x := range list {
			if !validID.MatchString(x.ID) || reserved.MatchString(x.ID) || strings.HasSuffix(x.ID, "-views") || ids[x.ID] || strings.TrimSpace(x.Name) == "" || strings.TrimSpace(x.Description) == "" {
				return fmt.Errorf("资源字段不完整或 ID 无效、重复：%s", x.ID)
			}
			ids[x.ID] = true
		}
		return nil
	}
	if i < 9 {
		if strings.TrimSpace(text) != "[]" {
			return errors.New("图片阶段确认标记无效")
		}
		for _, path := range imageKeys(v.Text[i-3], i) {
			f, e := r.Open(path)
			if e != nil {
				return e
			}
			_, e = decodeImage(f, true)
			f.Close()
			if e != nil {
				return fmt.Errorf("图片损坏或格式错误：%s", path)
			}
		}
		return nil
	}
	lookup := available(v)
	var list []Shot
	if json.Unmarshal([]byte(text), &list) != nil || len(list) == 0 {
		return errors.New("请至少填写一个镜头，并检查分镜 JSON 格式")
	}
	for _, x := range list {
		if ids[x.ID] || !validID.MatchString(x.ID) || x.Seconds <= 0 || strings.TrimSpace(x.Frame) == "" || strings.TrimSpace(x.Prompt) == "" {
			return fmt.Errorf("镜头 ID、时长或内容无效：%s", x.ID)
		}
		ids[x.ID] = true
		if _, _, e := references(x.Prompt, lookup); e != nil {
			return e
		}
	}
	return nil
}
func (a *App) Export() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		return "", e
	}
	defer r.Close()
	v, e := read(r)
	if e != nil {
		return "", e
	}
	if v.Ready != 10 {
		return "", errors.New("请先确认全部阶段再导出")
	}
	if e = validate(r, v, 9, v.Text[9]); e != nil {
		return "", e
	}
	var shots []Shot
	_ = json.Unmarshal([]byte(v.Text[9]), &shots)
	if e = r.MkdirAll("exports", 0755); e != nil {
		return "", e
	}
	name := time.Now().Format("20060102-150405.000000000")
	dest := "exports/." + name + ".partial"
	if e = r.Mkdir(dest, 0755); e != nil {
		return "", e
	}
	defer r.RemoveAll(dest)
	lookup := available(v)
	for j, x := range shots {
		d := fmt.Sprintf("%s/%03d", dest, j+1)
		if e = r.Mkdir(d, 0755); e != nil {
			return "", e
		}
		prompt, paths, err := references(x.Prompt, lookup)
		if err != nil {
			return "", err
		}
		if e = write(r, d+"/prompt.txt", []byte(prompt)); e != nil {
			return "", e
		}
		if e = put(r, d+"/shot.json", struct {
			Shot
			References []string `json:"references"`
		}{x, paths}); e != nil {
			return "", e
		}
		for n, path := range paths {
			b, err := r.ReadFile(path)
			if err != nil {
				return "", err
			}
			if e = write(r, fmt.Sprintf("%s/%02d.png", d, n+1), b); e != nil {
				return "", e
			}
		}
	}
	if e = write(r, dest+"/shots.json", []byte(v.Text[9])); e != nil {
		return "", e
	}
	final := "exports/" + name
	if e = r.Rename(dest, final); e != nil {
		return "", e
	}
	return final, nil
}
func decodeImage(f *os.File, pngOnly bool) (image.Image, error) {
	decoders <- struct{}{}
	defer func() { <-decoders }()
	cfg, format, e := image.DecodeConfig(f)
	if e != nil {
		return nil, e
	}
	if pngOnly && format != "png" {
		return nil, errors.New("需要 PNG 格式图片")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 48000000/cfg.Height {
		return nil, errors.New("图片不能超过 4800 万像素")
	}
	if _, e = f.Seek(0, 0); e != nil {
		return nil, e
	}
	img, _, e := image.Decode(f)
	return img, e
}
func (a *App) Preview(path string, large bool) (string, error) {
	a.mu.Lock()
	r, e := os.OpenRoot(a.dir)
	a.mu.Unlock()
	if e != nil {
		return "", e
	}
	defer r.Close()
	if !strings.HasSuffix(path, ".png") {
		return "", errors.New("仅支持预览 PNG 图片")
	}
	f, e := r.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	img, e := decodeImage(f, true)
	if e != nil {
		return "", e
	}
	size := 192
	if large {
		size = 1440
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if max(w, h) > size {
		dst := image.NewRGBA(image.Rect(0, 0, max(1, w*size/max(w, h)), max(1, h*size/max(w, h))))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = dst
	}
	var b bytes.Buffer
	e = png.Encode(&b, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes()), e
}
func (a *App) Upload(path string) error {
	src, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Filters: []runtime.FileFilter{{DisplayName: "Image", Pattern: "*.png;*.jpg;*.jpeg"}}})
	if e != nil || src == "" {
		return e
	}
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	img, e := decodeImage(f, false)
	if e != nil {
		return e
	}
	var buf bytes.Buffer
	if e = png.Encode(&buf, img); e != nil {
		return e
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		return e
	}
	defer r.Close()
	v, e := read(r)
	if e != nil {
		return e
	}
	for i := 6; i <= 8; i++ {
		for _, key := range imageKeys(v.Text[i-3], i) {
			if key == path && v.Ready >= i && v.hasPrompt(i) {
				if e = archive(r, path); e != nil {
					return e
				}
				return write(r, path, buf.Bytes())
			}
		}
	}
	return errors.New("资源不存在或该阶段尚未解锁")
}
func (a *App) Catalog(dir string, i int) ([]Asset, error) {
	if i < 3 || i > 5 {
		return nil, errors.New("阶段无效")
	}
	r, e := os.OpenRoot(dir)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	v, e := read(r)
	if e != nil {
		return nil, e
	}
	return assets(v.Text[i]), nil
}
func (a *App) ImportAsset(dir string, i int, id, hash string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if i < 3 || i > 5 || !validID.MatchString(id) {
		return errors.New("资源 ID 无效")
	}
	src, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer src.Close()
	dst, e := os.OpenRoot(a.dir)
	if e != nil {
		return e
	}
	defer dst.Close()
	v, e := read(dst)
	if e != nil {
		return e
	}
	if v.Ready < i || v.Hashes[i] != hash || !v.hasPrompt(i) {
		return errors.New("阶段尚未解锁或已变化，请刷新后重试")
	}
	old, e := read(src)
	if e != nil {
		return e
	}
	var list []json.RawMessage
	if v.Text[i] != "" && (assets(v.Text[i]) == nil || json.Unmarshal([]byte(v.Text[i]), &list) != nil) {
		return errors.New("请先修正当前 JSON 再导入")
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(old.Text[i]), &items); err != nil {
		return err
	}
	for _, x := range items {
		var sourceID string
		if json.Unmarshal(x["id"], &sourceID) != nil || sourceID != id {
			continue
		}
		newID := fmt.Sprintf("asset-%d", time.Now().UnixNano())
		x["origin"], _ = json.Marshal(old.Name + "/" + id)
		x["id"], _ = json.Marshal(newID)
		item, err := json.Marshal(x)
		if err != nil {
			return err
		}
		for n, path := range keys(i+3, id) {
			b, err := src.ReadFile(path)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			if e = write(dst, keys(i+3, newID)[n], b); e != nil {
				return e
			}
		}
		if e = archive(dst, file(i)); e != nil {
			return e
		}
		return put(dst, file(i), append(list, item))
	}
	return errors.New("来源资源已变化，请重新选择")
}

// Track links even while the shot list is an unfinished JSON draft.
func linkedAssets(v View) map[string]bool {
	linked := map[string]bool{}
	for _, match := range ref.FindAllStringSubmatch(v.Text[9], -1) {
		linked[match[1]] = true
	}
	for i := 3; i <= 5; i++ {
		for _, item := range assets(v.Text[i]) {
			for _, path := range keys(i+3, item.ID) {
				if v.Images[path] != "" {
					linked[item.ID] = true
				}
			}
		}
	}
	return linked
}

func protectAssetIDs(v View, i int, content string) error {
	next := map[string]bool{}
	for _, item := range assets(content) {
		next[item.ID] = true
	}
	for _, item := range append(assets(v.Text[i]), assets(v.Restore[file(i)])...) {
		if v.LinkedIDs[item.ID] && !next[item.ID] {
			return fmt.Errorf("资源 %s 已关联图片或分镜，不能修改或删除 ID", item.ID)
		}
	}
	return nil
}

// Keep the confirmed catalog separate from AI-writable stage files.
func snapshot(i int) string { return fmt.Sprintf(".director/approved-%d.json", i) }

func inspectLinks(r *os.Root, v *View) error {
	v.Restore = map[string]string{}
	for i := 3; i <= 5; i++ {
		path := snapshot(i)
		b, err := r.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if string(b) == v.Text[i] {
			continue
		}
		current := map[string]bool{}
		for _, x := range assets(v.Text[i]) {
			current[x.ID] = true
		}
		for _, x := range assets(string(b)) {
			if current[x.ID] || !validID.MatchString(x.ID) {
				continue
			}
			linked := v.LinkedIDs[x.ID]
			for _, key := range keys(i+3, x.ID) {
				if info, err := r.Stat(key); err == nil && info.Mode().IsRegular() {
					linked = true
				}
			}
			if linked {
				v.LinkedIDs[x.ID] = true
				v.Restore[file(i)] = string(b)

			}
		}
	}
	return nil
}
