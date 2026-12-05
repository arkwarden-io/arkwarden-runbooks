// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const examplesDir = "../../examples"

// example is a sample repository under examples/. Its docs/arkwarden holds the
// documents the tool wrote for it; go test -update (make golden) rewrites them.
type example struct {
	name string
	// withImport gives generate and verify the example's inventory.json and graph.json.
	withImport bool
}

var examples = []example{
	{"aws-standalone", false},
	{"azure-gcp-standalone", false},
	{"aws-with-import", true},
}

// canaries are values the examples' Terraform holds as attributes (tags, names,
// a placeholder secret). The tool never reads attribute values, so none of them
// may reach a document. Every one is spelled with "canary" so that a new one is
// caught by the last check of TestExamples too.
var canaries = []string{
	"cost-centre-canary-4471",
	"orderscanary9921",
	"replace-me-canary-Zx81Qv",
}

// copyExample copies an example, without its generated documents, into a new
// temporary directory.
func copyExample(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join(examplesDir, name)
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if rel == "docs" {
			return fs.SkipDir
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		b, err := os.ReadFile(p) //nolint:gosec // a file of the checked-in examples
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func (e example) importArgs(dir string) []string {
	if !e.withImport {
		return nil
	}
	return []string{"--inventory", filepath.Join(dir, "inventory.json"), "--graph", filepath.Join(dir, "graph.json")}
}

func (e example) generate(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := filepath.Join(dir, "docs", "arkwarden")
	args := append([]string{"generate", "--repo", dir, "--out", out, "--runbooks", "--controls", "--prose", "none"}, e.importArgs(dir)...)
	if r := runCLI(t, args...); r.code != 0 {
		t.Fatalf("generate exited %d: %s", r.code, r.stderr)
	}
	return snapshot(t, out)
}

func TestExamples(t *testing.T) {
	for _, e := range examples {
		t.Run(e.name, func(t *testing.T) {
			dir := copyExample(t, e.name)
			got := e.generate(t, dir)
			if len(got) == 0 {
				t.Fatal("generate wrote nothing")
			}

			// Deterministic: a second run, over the first run's output, changes nothing.
			again := e.generate(t, dir)
			if len(again) != len(got) {
				t.Fatalf("file sets differ between two runs: %d and %d files", len(got), len(again))
			}
			for name, body := range got {
				if again[name] != body {
					t.Errorf("%s differs between two runs", name)
				}
			}

			// verify accepts the documents it was just given.
			verify := append([]string{"verify", "--repo", dir, "--out", filepath.Join(dir, "docs", "arkwarden")}, e.importArgs(dir)...)
			if r := runCLI(t, verify...); r.code != 0 {
				t.Errorf("verify exited %d: %s", r.code, r.stderr)
			}

			// No document holds a value of the Terraform's attributes, and no
			// command is left with a region it could have been given.
			for name, body := range got {
				for _, c := range canaries {
					if strings.Contains(body, c) {
						t.Errorf("%s holds the attribute value %q", name, c)
					}
				}
				if strings.Contains(strings.ToLower(body), "canary") {
					t.Errorf("%s holds a value spelled like a canary", name)
				}
			}
			if e.withImport {
				for name, body := range got {
					for _, p := range []string{"<REGION>", "<ACCOUNT>"} {
						if strings.Contains(body, p) && name != "manifest.json" {
							t.Errorf("%s still has %s although the graph names it", name, p)
						}
					}
				}
			}

			// The committed documents are what the tool writes today.
			committed := filepath.Join(examplesDir, e.name, "docs", "arkwarden")
			if *update {
				if err := os.RemoveAll(committed); err != nil {
					t.Fatal(err)
				}
				for name, body := range got {
					p := filepath.Join(committed, filepath.FromSlash(name))
					if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				return
			}
			want := snapshot(t, committed)
			var names []string
			for name := range got {
				names = append(names, name)
			}
			for name := range want {
				if _, ok := got[name]; !ok {
					names = append(names, name)
				}
			}
			sort.Strings(names)
			for _, name := range names {
				switch {
				case want[name] == got[name]:
				case want[name] == "":
					t.Errorf("%s is written but not committed (run make golden and review the diff)", name)
				case got[name] == "":
					t.Errorf("%s is committed but no longer written (run make golden and review the diff)", name)
				default:
					t.Errorf("%s differs from the committed copy (run make golden and review the diff)", name)
				}
			}
		})
	}
}
