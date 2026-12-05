// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generated runs generate with the runbooks, so there are files to go stale,
// and returns the fixture directory, the output directory and a file outside
// the output directory that nothing may read, write or delete.
func generated(t *testing.T) (dir, out, outside string) {
	t.Helper()
	dir = fixture(t)
	out = filepath.Join(dir, "repo", "docs", "arkwarden")
	if r := runCLI(t, generateArgs(dir, "--runbooks")...); r.code != 0 {
		t.Fatalf("generate exited %d: %s", r.code, r.stderr)
	}
	outside = filepath.Join(dir, "repo", "docs", "outside.txt")
	if err := os.WriteFile(outside, []byte("precious\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, out, outside
}

// addToManifest lists extra files in <out>/manifest.json, as a pull request
// could.
func addToManifest(t *testing.T, out string, extra ...manifestFile) {
	t.Helper()
	name := filepath.Join(out, manifestName)
	b, err := os.ReadFile(name) //nolint:gosec // a temporary file
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m.Files = append(m.Files, extra...)
	if err := os.WriteFile(name, m.encode(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func symlink(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Skipf("cannot make a symbolic link here: %v", err)
	}
}

func assertUntouched(t *testing.T, outside string) {
	t.Helper()
	b, err := os.ReadFile(outside) //nolint:gosec // a temporary file
	if err != nil || string(b) != "precious\n" {
		t.Errorf("%s was changed or deleted: %q, %v", outside, b, err)
	}
}

func TestManifestPathsThatLeaveTheOutputDirectoryAreRefused(t *testing.T) {
	sum := hashOf([]byte("precious\n"))
	for name, bad := range map[string]string{
		"parent":        "../outside.txt",
		"deeper parent": "development/../../outside.txt",
		"absolute":      "",
		"backslash":     `..\outside.txt`,
		"unclean":       "development//architecture.md",
		"the manifest":  manifestName,
	} {
		t.Run(name, func(t *testing.T) {
			dir, out, outside := generated(t)
			if bad == "" {
				bad = outside
			}
			addToManifest(t, out, manifestFile{Path: bad, SHA256: sum})
			for _, args := range [][]string{
				generateArgs(dir),
				{"verify", "--repo", filepath.Join(dir, "repo"), "--out", out},
			} {
				r := runCLI(t, args...)
				if r.code == 0 || !strings.Contains(r.stderr, "not a clean relative path") {
					t.Errorf("%s exited %d with %q, want a refusal", args[0], r.code, r.stderr)
				}
				if strings.Contains(r.stderr+r.stdout, "precious") {
					t.Errorf("%s printed the content of a file outside the output directory", args[0])
				}
			}
			assertUntouched(t, outside)
		})
	}
}

func TestStaleFileBehindASymbolicLinkIsNotRemoved(t *testing.T) {
	dir, out, outside := generated(t)
	outsideDir := filepath.Dir(outside)
	symlink(t, outsideDir, filepath.Join(out, "escape"))
	symlink(t, outside, filepath.Join(out, "link.md"))
	sum := hashOf([]byte("precious\n"))
	addToManifest(t, out,
		manifestFile{Path: "escape/outside.txt", SHA256: sum},
		manifestFile{Path: "link.md", SHA256: sum},
	)
	// Without --runbooks the runbooks are stale too; the listed paths are
	// stale as well, and their hash matches, so only the link stops the removal.
	r := runCLI(t, generateArgs(dir)...)
	if r.code != 0 {
		t.Fatalf("generate exited %d: %s", r.code, r.stderr)
	}
	assertUntouched(t, outside)
	for _, want := range []string{"escape/outside.txt", "link.md"} {
		if !strings.Contains(r.stderr, want+": no longer generated, but left in place") {
			t.Errorf("stderr does not say %s was left in place:\n%s", want, r.stderr)
		}
	}
	assertUntouched(t, outside)
}

func TestDocumentsAreNotWrittenThroughASymbolicLink(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	out := filepath.Join(repo, "docs", "arkwarden")
	outsideDir := filepath.Join(repo, "docs", "elsewhere")
	if err := os.MkdirAll(outsideDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(out, 0o750); err != nil {
		t.Fatal(err)
	}
	symlink(t, outsideDir, filepath.Join(out, "development"))
	if r := runCLI(t, generateArgs(dir)...); r.code == 0 {
		t.Error("generate wrote through a symbolic link that leaves the output directory")
	}
	entries, err := os.ReadDir(outsideDir)
	if err != nil || len(entries) != 0 {
		t.Errorf("files were written outside the output directory: %v, %v", entries, err)
	}
}

func TestStaleFileEditedByHandIsKept(t *testing.T) {
	dir, out, _ := generated(t)
	edited := filepath.Join(out, "development", "runbooks", "db-restore.md")
	if err := os.WriteFile(edited, []byte("my own notes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := runCLI(t, generateArgs(dir)...)
	if r.code != 0 {
		t.Fatalf("generate exited %d: %s", r.code, r.stderr)
	}
	if b, err := os.ReadFile(edited); err != nil || string(b) != "my own notes\n" { //nolint:gosec // a temporary file
		t.Errorf("an edited stale file was removed or changed: %q, %v", b, err)
	}
	if !strings.Contains(r.stderr, "development/runbooks/db-restore.md: no longer generated, but left in place") {
		t.Errorf("stderr does not say the file was kept:\n%s", r.stderr)
	}
	if _, err := os.Stat(filepath.Join(out, "development", "runbooks", "storage-restore.md")); err == nil {
		t.Error("an unedited stale file was not removed")
	}
}
