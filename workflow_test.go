package main

import (
	"os"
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
		if e != nil || v.Ready != i+1 {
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
	if e != nil || v.Ready != 1 {
		t.Fatal("Downstream steps should be locked")
	}
	v, e = a.Save(v, 1, "new", v.Steps[1], "confirm")
	if e != nil || v.Ready != 2 {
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
	v := View{Text: make([]string, len(dirs)), LinkedIDs: map[string]bool{"hero": true}}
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
