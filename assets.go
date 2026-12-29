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
			err = fmt.Errorf("Missing asset %s", token)
			return token
		}
		if indices[path] == 0 {
			paths = append(paths, path)
			indices[path] = len(paths)
		}
		return fmt.Sprintf("@图片%d", indices[path])
	})
	if strings.Contains(prompt, "@{") {
		err = errors.New("Malformed resource tag")
	}
	return prompt, paths, err
}
func validate(r *os.Root, v View, i int, text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("Empty result")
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
			return errors.New("Expected a JSON array")
		}
		for _, x := range list {
			if !validID.MatchString(x.ID) || reserved.MatchString(x.ID) || strings.HasSuffix(x.ID, "-views") || ids[x.ID] || strings.TrimSpace(x.Name) == "" || strings.TrimSpace(x.Description) == "" {
				return fmt.Errorf("Invalid or duplicate asset: %s", x.ID)
			}
			ids[x.ID] = true
		}
		return nil
	}
	if i < 9 {
		if strings.TrimSpace(text) != "[]" {
			return errors.New("Image stage requires a completion marker")
		}
		for _, path := range imageKeys(v.Text[i-3], i) {
			f, e := r.Open(path)
			if e != nil {
				return e
			}
			_, e = png.DecodeConfig(f)
			f.Close()
			if e != nil {
				return fmt.Errorf("Invalid PNG: %s", path)
			}
		}
		return nil
	}
	lookup := available(v)
	var list []Shot
	if json.Unmarshal([]byte(text), &list) != nil || len(list) == 0 {
		return errors.New("Expected a non-empty shot array")
	}
	for _, x := range list {
		if ids[x.ID] || !validID.MatchString(x.ID) || x.Seconds <= 0 || strings.TrimSpace(x.Frame) == "" || strings.TrimSpace(x.Prompt) == "" {
			return fmt.Errorf("Invalid shot: %s", x.ID)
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
		return "", errors.New("Confirm all stages before export")
	}
	if e = validate(r, v, 9, v.Text[9]); e != nil {
		return "", e
	}
	var shots []Shot
	_ = json.Unmarshal([]byte(v.Text[9]), &shots)
	dest := "exports/" + time.Now().Format("20060102-150405.000")
	if e = r.MkdirAll(dest, 0755); e != nil {
		return "", e
	}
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
	return dest, write(r, dest+"/shots.json", []byte(v.Text[9]))
}
func decodeImage(f *os.File) (image.Image, error) {
	decoders <- struct{}{}
	defer func() { <-decoders }()
	cfg, _, e := image.DecodeConfig(f)
	if e != nil {
		return nil, e
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 48000000/cfg.Height {
		return nil, errors.New("Image exceeds 48 MP")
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
		return "", errors.New("PNG only")
	}
	f, e := r.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	img, e := decodeImage(f)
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
	img, e := decodeImage(f)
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
			if key == path && v.Ready >= i && v.Steps[i].Prompt != "" {
				if e = archive(r, path); e != nil {
					return e
				}
				return write(r, path, buf.Bytes())
			}
		}
	}
	return errors.New("Unknown or locked asset")
}
func (a *App) Catalog(dir string, i int) ([]Asset, error) {
	if i < 3 || i > 5 {
		return nil, errors.New("Invalid stage")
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
		return errors.New("Invalid asset")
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
	if v.Ready < i || v.Hashes[i] != hash || v.Steps[i].Prompt == "" {
		return errors.New("Stage locked or changed")
	}
	old, e := read(src)
	if e != nil {
		return e
	}
	list := assets(v.Text[i])
	if list == nil && v.Text[i] != "" {
		return errors.New("Fix current JSON before importing")
	}
	for _, x := range assets(old.Text[i]) {
		if x.ID != id {
			continue
		}
		x.Origin = old.Name + "/" + id
		x.ID = fmt.Sprintf("asset-%d", time.Now().UnixNano())
		for n, path := range keys(i+3, id) {
			b, err := src.ReadFile(path)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			if e = write(dst, keys(i+3, x.ID)[n], b); e != nil {
				return e
			}
		}
		if e = archive(dst, file(i)); e != nil {
			return e
		}
		return put(dst, file(i), append(list, x))
	}
	return errors.New("Source asset changed")
}
