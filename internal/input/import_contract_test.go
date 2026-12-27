// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// importDocuments returns the inventory/v1 or graph/v1 documents of
// arkwarden-import's conformance suite, which its own exporter is tested to
// write. testdata/import holds a copy; ARKWARDEN_IMPORT_DIR names a checkout to
// read them from instead, as the "Import contract" workflow does with main.
func importDocuments(t *testing.T, name string) []string {
	t.Helper()
	dir := filepath.Join("testdata", "import")
	if d := os.Getenv("ARKWARDEN_IMPORT_DIR"); d != "" {
		dir = filepath.Join(d, "conformance", "documents")
	}
	files, err := filepath.Glob(filepath.Join(dir, name, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no %s document in %s", name, dir)
	}
	return files
}

func TestReadsWhatImportWrites(t *testing.T) {
	for _, f := range importDocuments(t, "inventory") {
		if _, err := Load(Options{Repo: t.TempDir(), Inventory: f}); err != nil {
			t.Error(err)
		}
	}
	for _, f := range importDocuments(t, "graph") {
		if _, err := Load(Options{Repo: t.TempDir(), Graph: f}); err != nil {
			t.Error(err)
		}
	}
}

// A field a later Import adds is ignored. A wrong value in a field that is
// read is still an error, and so is the name of such a field in another case,
// which encoding/json would read as the field itself.
func TestNewImportFieldIsIgnored(t *testing.T) {
	for _, tt := range []struct{ name, list string }{{"inventory", "resources"}, {"graph", "nodes"}} {
		load := func(edit func(doc, first map[string]any)) error {
			raw, err := os.ReadFile(filepath.Join("testdata", "import", tt.name, "full.json"))
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			edit(doc, doc[tt.list].([]any)[0].(map[string]any))
			out, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			write(t, dir, "doc.json", string(out))
			o := Options{Repo: dir, Inventory: filepath.Join(dir, "doc.json")}
			if tt.name == "graph" {
				o = Options{Repo: dir, Graph: filepath.Join(dir, "doc.json")}
			}
			_, err = Load(o)
			return err
		}
		if err := load(func(doc, first map[string]any) { doc["later"], first["later"] = 1, "x" }); err != nil {
			t.Errorf("%s with new fields: %v", tt.name, err)
		}
		for name, edit := range map[string]func(doc, first map[string]any){
			"Cloud":         func(doc, _ map[string]any) { doc["Cloud"] = "<b>x</b>" },
			"Kind or Owner": func(_, first map[string]any) { first["Kind"], first["Owner"], first["Type"] = "x", "x", "x" },
			"\u017fchema":   func(doc, _ map[string]any) { doc["\u017fchema"] = "x" }, // a long s folds to s
		} {
			if err := load(edit); err == nil {
				t.Errorf("%s: a field named %s was accepted", tt.name, name)
			}
		}
		if err := load(func(_, first map[string]any) { first["account"] = 7 }); err == nil || !strings.Contains(err.Error(), "account") {
			t.Errorf("%s with a number as account: err = %v", tt.name, err)
		}
	}
}
