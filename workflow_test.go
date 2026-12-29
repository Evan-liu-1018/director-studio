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
