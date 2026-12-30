package main

import (
	"encoding/json"
	"image"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReferenceOrderAndMissingResources(t *testing.T) {
	lookup := map[string]string{"@{hero}": "a.png", "@{hall}": "b.png"}
	names := map[string]string{"@{hero}": "Hero", "@{hall}": "Hall"}
	_, paths, e := references("@{hall} @{hero} @{hall}", lookup, names)
	if e != nil || len(paths) != 2 || paths[0] != "b.png" || paths[1] != "a.png" {
		t.Fatalf("Unexpected export order: %v, %v", paths, e)
	}
	if _, _, e = references("@{unknown}", lookup, names); e == nil {
		t.Fatal("Unknown asset was accepted")
	}
}

func TestResourceLineCarriesAssetNames(t *testing.T) {
	lookup := map[string]string{"@{hero}": "a.png", "@{hall}": "b.png", "@{hero:views}": "c.png"}
	names := map[string]string{"@{hero}": "Hero", "@{hall}": "Hall", "@{hero:views}": "Hero · 三视图"}
	cases := []struct {
		name, prompt, want string
		overrides          map[string]string
	}{
		{
			name:   "labels the resource line only",
			prompt: "资源引用（按出场顺序）：@{hall}、@{hero}、@{hall}\n中景，@{hero} 站在 @{hall} 的门前。",
			want:   "资源引用（按出场顺序）：@图片1：Hall、@图片2：Hero、@图片1：Hall\n中景，@图片2 站在 @图片1 的门前。",
		},
		{
			name:   "prompts without a resource line stay unchanged",
			prompt: "中景，@{hero} 站在 @{hall} 的门前。",
			want:   "中景，@图片1 站在 @图片2 的门前。",
		},
		{
			name:   "three view names follow the editor",
			prompt: "资源引用：@{hero:views}、@{hero}",
			want:   "资源引用：@图片1：Hero · 三视图、@图片2：Hero",
		},
		{
			name:   "already labelled references are kept",
			prompt: "资源引用：@{hall}、@图片1：Hall、@图片2: Hall",
			want:   "资源引用：@图片1：Hall、@图片1：Hall、@图片2: Hall",
		},
		{
			name:   "numbers beyond the used resources are kept",
			prompt: "资源引用：@{hall}、@图片5",
			want:   "资源引用：@图片1：Hall、@图片5",
		},
		{
			name:      "missing names leave the number bare",
			prompt:    "资源引用：@{hall}、@{hero}",
			want:      "资源引用：@图片1：Hall、@图片2",
			overrides: map[string]string{"@{hall}": "Hall"},
		},
		{
			name:   "half width colon counts as a label",
			prompt: "资源引用：@{hall}、@图片1: Hall",
			want:   "资源引用：@图片1：Hall、@图片1: Hall",
		},
		{
			name:   "zero is not a reference number",
			prompt: "资源引用：@{hall}、@图片0",
			want:   "资源引用：@图片1：Hall、@图片0",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			list := names
			if c.overrides != nil {
				list = c.overrides
			}
			prompt, paths, e := references(c.prompt, lookup, list)
			if e != nil || prompt != c.want {
				t.Fatalf("Got %q, want %q (%v)", prompt, c.want, e)
			}
			if c.name == "labels the resource line only" && (len(paths) != 2 || paths[0] != "b.png" || paths[1] != "a.png") {
				t.Fatalf("Export order changed: %v", paths)
			}
		})
	}
}

func TestAssetNamesMatchCatalogs(t *testing.T) {
	v := View{Text: make([]string, len(dirs))}
	v.Text[3] = `[{"id":"hero","name":"Hero"},{"id":"bad id","name":"Bad"}]`
	v.Text[4] = `[{"id":"hall","name":"Hall"}]`
	v.Text[5] = `[{"id":"cup","name":"Cup"}]`
	want := map[string]string{
		"@{hero}":       "Hero",
		"@{hero:views}": "Hero · 三视图",
		"@{hall}":       "Hall",
		"@{cup}":        "Cup",
	}
	got := assetNames(v)
	if len(got) != len(want) {
		t.Fatalf("Got %v", got)
	}
	for tag, name := range want {
		if got[tag] != name {
			t.Fatalf("%s: got %q, want %q", tag, got[tag], name)
		}
	}
	if _, ok := got["@{bad id}"]; ok {
		t.Fatal("Unusable ID produced a name")
	}
}

func TestExportLabelsResourceLine(t *testing.T) {
	a := App{dir: filepath.Join(t.TempDir(), "chapter")}
	if err := createChapter(a.dir, "Source", blank()); err != nil {
		t.Fatal(err)
	}
	v, err := a.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	confirm := func(i int, content string) {
		t.Helper()
		v, err = a.Save(v, i, content, Step{Prompt: "Generate"}, "confirm")
		if err != nil {
			t.Fatalf("Stage %d: %v", i, err)
		}
	}
	confirm(1, "Rewrite")
	confirm(2, "Script")
	confirm(4, `[{"id":"hall","name":"Hall","description":"Large"}]`)
	confirm(5, `[{"id":"cup","name":"Cup","description":"Blue","prompt3D":"3D动漫风格 cup"}]`)
	confirm(3, `[{"id":"hero","name":"Hero","description":"3D动漫风格 tall"}]`)
	for _, path := range []string{keys(7, "hall")[0], keys(8, "cup")[0], keys(6, "hero")[0], keys(6, "hero")[1]} {
		f, err := os.Create(filepath.Join(a.dir, path))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 1, 1)))
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	const shots = `[{"id":"shot","seconds":1,"frame":"Wide","prompt":"资源引用（按出场顺序）：@{hall}、@{hero}、@{hall}、@{hero:views}、@{cup}\n场景描述：@{hero} 站在 @{hall} 里，拿着 @{cup}。"}]`
	v, err = a.Save(v, 9, shots, v.Steps[9], "draft")
	if err != nil {
		t.Fatal(err)
	}
	out, err := a.Export(v.Hashes[9])
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(a.dir, out, "001", "prompt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	want := "资源引用（按出场顺序）：@图片1：Hall、@图片2：Hero、@图片1：Hall、@图片3：Hero · 三视图、@图片4：Cup\n场景描述：@图片2 站在 @图片1 里，拿着 @图片4。"
	if string(b) != want {
		t.Fatalf("Got %q, want %q", b, want)
	}
	b, err = os.ReadFile(filepath.Join(a.dir, out, "001", "shot.json"))
	if err != nil {
		t.Fatal(err)
	}
	var shot struct {
		References []string `json:"references"`
	}
	if err := json.Unmarshal(b, &shot); err != nil {
		t.Fatal(err)
	}
	wantPaths := []string{keys(7, "hall")[0], keys(6, "hero")[0], keys(6, "hero")[1], keys(8, "cup")[0]}
	if len(shot.References) != len(wantPaths) {
		t.Fatalf("Got %v, want %v", shot.References, wantPaths)
	}
	for i, p := range wantPaths {
		if shot.References[i] != p {
			t.Fatalf("Got %v, want %v", shot.References, wantPaths)
		}
	}
}

func TestExternalEditInvalidatesDependentSteps(t *testing.T) {
	a := App{dir: t.TempDir()}
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	defer closeQuietly(r)
	for _, p := range []string{".director/history", dirs[0], dirs[1], dirs[2]} {
		if e = r.MkdirAll(p, 0755); e != nil {
			t.Fatal(e)
		}
	}
	if e = put(r, manifest, Project{"Sample", blank()}); e != nil {
		t.Fatal(e)
	}
	v, e := read(r)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		if i > 0 {
			if _, err := a.Save(v, i, "draft", Step{}, "confirm"); err == nil {
				t.Fatal("Missing prompt accepted")
			}
		}
		v, e = a.Save(v, i, "draft", Step{Prompt: "Adapt"}, "confirm")
		if e != nil || !v.Confirmed[i] || !v.Unlocked[i+1] {
			t.Fatalf("Step %d failed: %v", i, e)
		}
	}
	if e = write(r, file(1), []byte("new")); e != nil {
		t.Fatal(e)
	}
	if _, err := a.Save(v, 1, "stale", v.Steps[1], "draft"); err == nil {
		t.Fatal("External edit overwritten")
	}
	v, e = read(r)
	if e != nil || !v.Unlocked[1] || v.Unlocked[2] {
		t.Fatal("Downstream steps should be locked")
	}
	v, e = a.Save(v, 1, "new", v.Steps[1], "confirm")
	if e != nil || !v.Unlocked[2] || v.Unlocked[3] {
		t.Fatal("Script must be reapproved")
	}
}

func TestStageDefaultsAndOverrides(t *testing.T) {
	defaults := blank()
	defaults[1].Prompt = "First"
	project := newProject("Sample", "Source", defaults)
	if project.Steps[1].Prompt != "" || defaults[1].Prompt != "First" {
		t.Fatal("Creating a chapter should leave the prompt inherited")
	}

	a := App{dir: t.TempDir()}
	r, err := os.OpenRoot(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(r)
	if err = r.Mkdir(".director", 0755); err != nil {
		t.Fatal(err)
	}
	if err = put(r, manifest, project); err != nil {
		t.Fatal(err)
	}
	v, err := read(r)
	if err != nil {
		t.Fatal(err)
	}
	defaults[1].Prompt = "Updated"
	step := defaults[1]
	step.App = "WorkBuddy"
	step.AppOverride = true
	v, err = a.Save(v, 1, "", step, "config")
	if err != nil {
		t.Fatal(err)
	}
	if v.Steps[1] != step {
		t.Fatal("Saved stage should retain the effective prompt and app override")
	}
	step.App = defaults[1].App
	step.AppOverride = false
	v, err = a.Save(v, 1, "", step, "config")
	if err != nil || v.Steps[1] != step {
		t.Fatalf("Failed to restore the default app: %v", err)
	}
}

func TestTrashRequiresWorkspaceManifest(t *testing.T) {
	path := t.TempDir()
	if validateTrashTarget(path) == nil {
		t.Fatal("Accepted an unrelated directory")
	}
	r, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(r)
	if err := r.Mkdir(".director", 0755); err != nil {
		t.Fatal(err)
	}
	if err := r.Mkdir(dirs[0], 0755); err != nil {
		t.Fatal(err)
	}
	if err := write(r, file(0), []byte("Source")); err != nil {
		t.Fatal(err)
	}
	if err := put(r, manifest, Project{}); err != nil {
		t.Fatal(err)
	}
	if validateTrashTarget(path) == nil {
		t.Fatal("Accepted an incomplete manifest")
	}
	if err := put(r, manifest, Project{"Sample", blank()}); err != nil {
		t.Fatal(err)
	}
	if err := validateTrashTarget(path); err != nil {
		t.Fatal(err)
	}
}

func TestExternalCatalogCannotDropReferencedIDs(t *testing.T) {
	r, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(r)
	if err = r.Mkdir(".director", 0755); err != nil {
		t.Fatal(err)
	}
	const saved = `[{"id":"hero","name":"Hero","description":"Blue","custom":1}]`
	if err = write(r, snapshot(3), []byte(saved)); err != nil {
		t.Fatal(err)
	}
	v := View{Text: make([]string, len(dirs))}
	v.Text[9] = "@{hero}"
	v.Text[3] = "[]"
	if err = inspectLinks(r, &v); err != nil {
		t.Fatal(err)
	}
	if v.Restore[file(3)] != saved || protectAssetIDs(v, 3, "[]") == nil {
		t.Fatal("A linked ID must be recoverable and required on confirmation")
	}
	if err = protectAssetIDs(v, 3, saved); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateDraftDoesNotInheritAssetLinks(t *testing.T) {
	r, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(r)
	if err := r.Mkdir(".director", 0755); err != nil {
		t.Fatal(err)
	}
	v := View{Text: make([]string, len(dirs)), Images: map[string]string{keys(6, "hero")[0]: "stamp"}}
	v.Text[3] = `[{"id":"hero"},{"id":"guest"}]`
	v.Text[4] = v.Text[3]
	v.Text[9] = "@{guest:views}"
	if err := write(r, snapshot(3), []byte(v.Text[3])); err != nil {
		t.Fatal(err)
	}
	if err := inspectLinks(r, &v); err != nil {
		t.Fatal(err)
	}
	if !v.LinkedIDs[file(3)]["hero"] || !v.LinkedIDs[file(3)]["guest"] {
		t.Fatal("Portrait and shot links must protect the character IDs")
	}
	if err := protectAssetIDs(v, 4, "[]"); err != nil {
		t.Fatal(err)
	}
}

func TestPortraitLaunchRequirements(t *testing.T) {
	v := View{Project: Project{Steps: blank()}, Images: map[string]string{}}
	paths := keys(6, "hero")
	v.Steps[6].Prompt = "Portrait"
	if err := validateLaunchPrompt(v, 6, paths[0]); err != nil {
		t.Fatal(err)
	}
	if validateLaunchPrompt(v, 6, "") == nil {
		t.Fatal("Batch accepted without a views prompt")
	}
	v.Steps[6].ViewsPrompt = "Turnaround"
	if err := validateLaunchPrompt(v, 6, ""); err != nil {
		t.Fatal(err)
	}
	v.Images[keys(6, "other")[0]] = "stamp"
	if validateLaunchPrompt(v, 6, paths[1]) == nil {
		t.Fatal("Another character's portrait was accepted as the reference")
	}
	v.Images[paths[0]] = "stamp"
	v.Steps[6].Prompt = ""
	if err := validateLaunchPrompt(v, 6, paths[1]); err != nil {
		t.Fatal(err)
	}
	if validateLaunchPrompt(v, 6, "") == nil {
		t.Fatal("Batch accepted without a portrait prompt")
	}
}

func TestImageDefaultsAndPropPrompts(t *testing.T) {
	steps := newSettings().Defaults
	if steps[6].Prompt == "" || steps[6].ViewsPrompt == "" || steps[7].Prompt == "" || steps[8].Prompt == "" {
		t.Fatal("Missing image generation defaults")
	}
	v := View{Text: make([]string, len(dirs))}
	const prop = `[{"id":"cup","name":"Cup","description":"Ceramic","prompt3D":"Render"}]`
	if err := validate(v, 5, prop); err != nil {
		t.Fatal(err)
	}
	const incomplete = `[{"id":"cup","name":"Cup","description":"Ceramic"}]`
	if validate(v, 5, incomplete) == nil {
		t.Fatal("A missing 3D prompt was accepted")
	}
	const wrongCase = `[{"id":"cup","name":"Cup","description":"Ceramic","prompt3d":"Render"}]`
	if validate(v, 5, wrongCase) == nil {
		t.Fatal("A miscapitalized prompt key was accepted")
	}
	const shadowed = `[{"id":"cup","name":"Cup","description":"Ceramic","prompt3D":"","Prompt3D":"Render"}]`
	if validate(v, 5, shadowed) == nil {
		t.Fatal("A case variant masked an empty prompt3D")
	}
}

func TestIndependentAssetBranches(t *testing.T) {
	a := App{dir: t.TempDir() + "/chapter"}
	if err := createChapter(a.dir, "Source", blank()); err != nil {
		t.Fatal(err)
	}
	v, err := a.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	confirm := func(i int, content string) {
		t.Helper()
		v, err = a.Save(v, i, content, Step{Prompt: "Generate"}, "confirm")
		if err != nil {
			t.Fatalf("Stage %d: %v", i, err)
		}
	}
	confirm(1, "Rewrite")
	confirm(2, "Script")
	confirm(4, `[{"id":"hall","name":"Hall","description":"Large"},{"id":"park","name":"Park","description":"Green"}]`)
	if !v.Unlocked[7] || v.Unlocked[6] || v.Unlocked[8] || v.Unlocked[9] {
		t.Fatal("Only scene generation should be unlocked among image and shot stages")
	}
	confirm(5, "[]")
	confirm(3, "[]")
	if len(v.Confirmed) != 6 || !v.Unlocked[9] {
		t.Fatal("Shots should be available without image approvals")
	}
	const shots = `[{"id":"shot","seconds":1,"frame":"Wide","prompt":"Pan @{hall}"}]`
	v, err = a.Save(v, 9, shots, v.Steps[9], "draft")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Export(v.Hashes[9]); err == nil {
		t.Fatal("Export accepted a missing reference")
	}
	path := keys(7, "hall")[0]
	full := filepath.Join(a.dir, path)
	if err := os.WriteFile(full, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Export(v.Hashes[9]); err == nil {
		t.Fatal("Export accepted a corrupt reference")
	}
	f, err := os.Create(full)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 1, 1)))
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Export(v.Hashes[9]); err != nil {
		t.Fatalf("Unused park image should be optional: %v", err)
	}
	v, err = a.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RemoveImage(path, v.Images[path]); err != nil {
		t.Fatal(err)
	}
	confirm(4, `[{"id":"hall","name":"Hall","description":"Small"}]`)
	if !v.Unlocked[9] || !v.Confirmed[3] || !v.Confirmed[5] || v.Text[9] != shots {
		t.Fatal("Editing a scene should preserve the other catalogs and shots")
	}
}

func TestDuplicateAssetIDAcrossBranches(t *testing.T) {
	v := View{Text: make([]string, len(dirs))}
	v.Text[5] = `[{"id":"cup"}]`
	if validate(v, 4, `[{"id":"cup","name":"Cafe","description":"Bright"}]`) == nil {
		t.Fatal("Scene reused a prop ID")
	}
}

func TestLegacyChapterRecoveryAndCatalogOwnership(t *testing.T) {
	a := App{dir: filepath.Join(t.TempDir(), "chapter")}
	if err := createChapter(a.dir, "Source", blank()); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(r)
	const scene = `[{"id":"hall","name":"Hall","description":"Large"}]`
	const shots = `[{"id":"shot","seconds":1,"frame":"Wide","prompt":"Pan @{hall}"}]`
	for i, text := range []string{"Source", "Rewrite", "Script", "[]", scene, "[]"} {
		if err := write(r, file(i), []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := write(r, file(9), []byte(shots)); err != nil {
		t.Fatal(err)
	}
	v, err := read(r)
	if err != nil {
		t.Fatal(err)
	}
	for i := range v.Confirmed {
		v.Steps[i].Approved = v.Hashes[i]
	}
	if err := put(r, manifest, v.Project); err != nil {
		t.Fatal(err)
	}
	v, err = openChapter(r)
	if err != nil || !v.LinkedIDs[file(4)]["hall"] || !v.Unlocked[9] {
		t.Fatalf("Opening a legacy chapter must protect shot references immediately: %v", err)
	}
	if err := write(r, file(4), []byte("[]")); err != nil {
		t.Fatal(err)
	}
	v, err = openChapter(r)
	if err != nil || v.Restore[file(4)] != scene || v.Unlocked[9] || !v.Unlocked[5] {
		t.Fatalf("Missing scene should be recoverable without locking props: %v", err)
	}
	step := Step{Prompt: "Extract"}
	const prop = `[{"id":"hall","name":"Prop","description":"Metal","prompt3D":"Render"}]`
	if _, err := a.Save(v, 5, prop, step, "confirm"); err == nil {
		t.Fatal("A prop claimed the missing scene ID")
	}
	v, err = a.Save(v, 4, v.Restore[file(4)], step, "confirm")
	if err != nil || !v.Unlocked[9] || v.Text[9] != shots || v.Restore[file(4)] != "" {
		t.Fatalf("Restoring the scene should unlock the original shots: %v", err)
	}
}

func TestLegacyImagePromptsRequireReconfirmation(t *testing.T) {
	v := View{Project: Project{Steps: blank()}, Text: make([]string, len(dirs)), Hashes: make([]string, len(dirs))}
	for i := 0; i < preparationCount; i++ {
		v.Steps[i].Approved = "approved"
		v.Hashes[i] = "approved"
	}
	v.Text[3] = `[{"id":"hero","name":"Hero","description":"Blue"}]`
	v.Text[4] = "[]"
	v.Text[5] = `[{"id":"cup","name":"Cup","description":"Ceramic"}]`
	v.updateProgress()
	if v.Confirmed[3] || v.Confirmed[5] || v.Unlocked[6] || v.Unlocked[8] || v.Unlocked[9] {
		t.Fatal("Legacy approvals bypassed the image prompt requirements")
	}
	if !v.Unlocked[3] || !v.Unlocked[5] || !v.Unlocked[7] {
		t.Fatal("Legacy catalogs must remain editable and preserve scene progress")
	}
}

func TestWorkBuddyLinkCarriesPromptAndWorkspace(t *testing.T) {
	const prompt = "请读取 .director/tasks/scene-1.md 并按照其中的要求执行。"
	const cwd = "/Users/me/第一章 雪夜"
	link := workbuddyLink(prompt, cwd)
	if !strings.HasPrefix(link, "workbuddy://task?action=start&prompt=") {
		t.Fatalf("Unexpected WorkBuddy link shape: %s", link)
	}
	if strings.Contains(link, "+") {
		t.Fatalf("Spaces must be percent-encoded: %s", link)
	}
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatalf("WorkBuddy link must parse: %v", err)
	}
	query := parsed.Query()
	if parsed.Scheme != "workbuddy" || parsed.Host != "task" {
		t.Fatalf("WorkBuddy link must target the task host: %s", link)
	}
	if query.Get("action") != "start" || query.Get("prompt") != prompt || query.Get("cwd") != cwd {
		t.Fatalf("WorkBuddy link lost its parameters: %v", query)
	}
	if plain := workbuddyLink(prompt, ""); strings.Contains(plain, "cwd=") || !strings.HasPrefix(plain, "workbuddy://task?") {
		t.Fatalf("WorkBuddy link without workspace must omit cwd: %s", plain)
	}
	if workbuddyPrefillPath("") != "" {
		t.Fatal("An empty target cannot prefill WorkBuddy")
	}
}

func TestWorkBuddyPrefillPathRequiresScheme(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Info.plist scheme inspection only runs on macOS")
	}
	const plist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>CFBundleURLTypes</key><array><dict><key>CFBundleURLSchemes</key><array><string>workbuddy</string></array></dict></array></dict></plist>`
	makeApp := func(scheme string) string {
		t.Helper()
		app := filepath.Join(t.TempDir(), "WorkBuddy.app")
		contents := filepath.Join(app, "Contents")
		if err := os.MkdirAll(contents, 0755); err != nil {
			t.Fatal(err)
		}
		info := strings.Replace(plist, "<string>workbuddy</string>", "<string>"+scheme+"</string>", 1)
		if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(info), 0600); err != nil {
			t.Fatal(err)
		}
		return app
	}
	if app := makeApp("workbuddy"); workbuddyPrefillPath(app) != app {
		t.Fatal("An app declaring the workbuddy scheme should be used for prefill")
	}
	if app := makeApp("workbuddy-ai"); workbuddyPrefillPath(app) != "" {
		t.Fatal("An app without the workbuddy scheme was used for prefill")
	}
	if workbuddyPrefillPath("") != "" {
		t.Fatal("An empty target cannot prefill WorkBuddy")
	}
}

func TestPromptChangeKeepsApproval(t *testing.T) {
	a := App{dir: filepath.Join(t.TempDir(), "chapter")}
	if err := createChapter(a.dir, "Source", blank()); err != nil {
		t.Fatal(err)
	}
	v, err := a.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	for i, text := range []string{"Source", "Rewrite", "Script"} {
		v, err = a.Save(v, i, text, Step{Prompt: "Adapt"}, "confirm")
		if err != nil || !v.Confirmed[i] {
			t.Fatalf("Stage %d: %v", i, err)
		}
	}
	step := v.Steps[1]
	step.Prompt = "Adapt in first person"
	v, err = a.Save(v, 1, "Rewrite", step, "config")
	if err != nil {
		t.Fatal(err)
	}
	if !v.Confirmed[1] || !v.Unlocked[2] || v.Steps[1].Prompt != step.Prompt {
		t.Fatal("Editing a prompt should keep the confirmation and downstream access")
	}
}

func TestSaveRejectsUnknownAction(t *testing.T) {
	a := App{dir: filepath.Join(t.TempDir(), "chapter")}
	if err := createChapter(a.dir, "Source", blank()); err != nil {
		t.Fatal(err)
	}
	v, err := a.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(a.dir, manifest))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.Save(v, 0, "Changed", v.Steps[0], "publish"); err == nil {
		t.Fatal("Unknown save action was accepted")
	}
	after, err := os.ReadFile(filepath.Join(a.dir, manifest))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("Unknown save action modified the chapter configuration")
	}
}

// The 6-9 branches of pendingRestore are defensive: Confirmed already requires an empty Restore
// entry, so those stages stay locked. This test pins the mapping itself.
func TestPendingRestoreCoversImageAndShotStages(t *testing.T) {
	v := View{Restore: map[string]string{}}
	for i := 1; i <= 9; i++ {
		if pendingRestore(v, i) {
			t.Fatalf("Stage %d should not wait for a restore", i)
		}
	}
	for _, catalog := range []int{3, 4, 5} {
		v.Restore[file(catalog)] = "saved"
		for i := 1; i <= 9; i++ {
			want := i == catalog || i == catalog+3 || i == 9
			if pendingRestore(v, i) != want {
				t.Fatalf("Stage %d restore state for catalog %d: %v", i, catalog, pendingRestore(v, i))
			}
		}
		delete(v.Restore, file(catalog))
	}
}

func TestLaunchBlocksCatalogAwaitingRestore(t *testing.T) {
	a := App{dir: filepath.Join(t.TempDir(), "chapter")}
	if err := createChapter(a.dir, "Source", blank()); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer closeQuietly(r)
	const hero = `[{"id":"hero","name":"Hero","description":"Blue"}]`
	const shots = `[{"id":"shot","seconds":1,"frame":"Wide","prompt":"Pan @{hero}"}]`
	for i, text := range []string{"Source", "Rewrite", "Script", hero, "[]", "[]"} {
		if err := write(r, file(i), []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := write(r, file(9), []byte(shots)); err != nil {
		t.Fatal(err)
	}
	v, err := read(r)
	if err != nil {
		t.Fatal(err)
	}
	for i := range v.Confirmed {
		v.Steps[i].Prompt = "Generate"
		v.Steps[i].Approved = v.Hashes[i]
	}
	if err := put(r, manifest, v.Project); err != nil {
		t.Fatal(err)
	}
	// Opening once records the catalog snapshot the restore path depends on.
	if _, err = openChapter(r); err != nil {
		t.Fatal(err)
	}
	if err := write(r, file(3), []byte("[]")); err != nil {
		t.Fatal(err)
	}
	v, err = openChapter(r)
	if err != nil {
		t.Fatal(err)
	}
	if v.Restore[file(3)] != hero || !v.Unlocked[3] {
		t.Fatalf("Stage 3 should stay editable while its catalog awaits restore: %v, %v", v.Restore, v.Unlocked)
	}
	if _, err = a.Launch(3, "task", v.Hashes[3], ""); err == nil || err.Error() != "请先恢复已关联的资源 ID" {
		t.Fatalf("Launch should block a catalog awaiting restore: %v", err)
	}
}

func TestImageKeysSkipUnusableIDs(t *testing.T) {
	const catalog = `[{"id":"hero"},{"id":"hero-views"},{"id":"con"},{"id":"com1"},{"id":"Hero"}]`
	got := imageKeys(catalog, 6)
	if len(got) != 2 || got[0] != "06-portraits/hero.png" || got[1] != "06-portraits/hero-views.png" {
		t.Fatalf("Unusable IDs produced image keys: %v", got)
	}
	v := View{Text: make([]string, len(dirs))}
	v.Text[3] = catalog
	lookup := available(v)
	if lookup["@{hero}"] != "06-portraits/hero.png" || lookup["@{hero:views}"] != "06-portraits/hero-views.png" {
		t.Fatalf("Usable IDs must stay referenceable: %v", lookup)
	}
	if _, ok := lookup["@{con}"]; ok {
		t.Fatal("A reserved ID became referenceable")
	}
	if _, ok := lookup["@{hero-views}"]; ok {
		t.Fatal("A suffixed ID became referenceable")
	}
}

func TestChapterNumberingSurvivesRename(t *testing.T) {
	for _, c := range []struct {
		name string
		want int
	}{{"第12章", 12}, {"第0章", 0}, {"序章", 0}, {"第十二章", 0}} {
		if got := chapterNumber(c.name); got != c.want {
			t.Fatalf("chapterNumber(%q) = %d, want %d", c.name, got, c.want)
		}
	}
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, marker), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := rememberNumber(filepath.Join(base, "第7章")); err != nil {
		t.Fatal(err)
	}
	if last, err := lastNumber(base); err != nil || last != 7 {
		t.Fatalf("Highest chapter number was not remembered: %d, %v", last, err)
	}
	if err := rememberNumber(filepath.Join(base, "第3章")); err != nil {
		t.Fatal(err)
	}
	if last, err := lastNumber(base); err != nil || last != 7 {
		t.Fatalf("A smaller chapter number replaced the highest one: %d, %v", last, err)
	}
}
