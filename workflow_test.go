package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestReferenceOrderAndMissingResources(t *testing.T) {
	lookup := map[string]string{"@{hero}": "a.png", "@{hall}": "b.png"}
	_, paths, e := references("@{hall} @{hero} @{hall}", lookup)
	if e != nil || len(paths) != 2 || paths[0] != "b.png" || paths[1] != "a.png" {
		t.Fatalf("Unexpected export order: %v, %v", paths, e)
	}
	if _, _, e = references("@{unknown}", lookup); e == nil {
		t.Fatal("Unknown asset was accepted")
	}
}

func TestExternalEditInvalidatesDependentSteps(t *testing.T) {
	a := App{dir: t.TempDir()}
	r, e := os.OpenRoot(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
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
	defer r.Close()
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
	defer r.Close()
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
	defer r.Close()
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
	defer r.Close()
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
	f.Close()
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
	defer r.Close()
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
