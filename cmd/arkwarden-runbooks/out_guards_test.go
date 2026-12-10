// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutMustBeADirectoryOfItsOwnBelowTheRepository(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	manifestPath := filepath.Join(repo, manifestName)
	if err := os.WriteFile(manifestPath, []byte(`{"name":"my-pwa"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{".", repo, filepath.Join(repo, "docs", "..")} {
		args := []string{"generate", "--repo", repo, "--graph", filepath.Join(dir, "graph.json"),
			"--inventory", filepath.Join(dir, "inventory.json"), "--out", out, "--runbooks"}
		if r := runCLI(t, args...); r.code != 2 || !strings.Contains(r.stderr, "the repository itself") {
			t.Errorf("--out %s: exit %d: %s", out, r.code, r.stderr)
		}
	}
	if b, _ := os.ReadFile(manifestPath); string(b) != `{"name":"my-pwa"}` { //nolint:gosec // a temporary file
		t.Errorf("the repository's own manifest.json was replaced: %s", b)
	}
}

func TestOutThroughASymbolicLinkIsRefused(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	elsewhere := filepath.Join(dir, "elsewhere")
	if err := os.MkdirAll(elsewhere, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	symlink(t, elsewhere, filepath.Join(repo, "docs", "arkwarden"))
	args := generateArgs(dir, "--runbooks")
	if r := runCLI(t, args...); r.code != 2 || !strings.Contains(r.stderr, "symbolic link") {
		t.Errorf("generate: exit %d: %s", r.code, r.stderr)
	}
	if r := runCLI(t, "verify", "--repo", repo, "--out", filepath.Join(repo, "docs", "arkwarden")); r.code != 2 {
		t.Errorf("verify: exit %d: %s", r.code, r.stderr)
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Errorf("files were written through the link: %v", entries)
	}
	// A link on the way to --out is refused too.
	symlink(t, elsewhere, filepath.Join(repo, "linked"))
	r := runCLI(t, "generate", "--repo", repo, "--out", filepath.Join(repo, "linked", "arkwarden"))
	if r.code != 2 || !strings.Contains(r.stderr, "symbolic link") {
		t.Errorf("link on the way: exit %d: %s", r.code, r.stderr)
	}
}

func TestManifestOfAnotherToolIsNotReplaced(t *testing.T) {
	dir := fixture(t)
	out := filepath.Join(dir, "repo", "docs", "arkwarden")
	if err := os.MkdirAll(out, 0o750); err != nil {
		t.Fatal(err)
	}
	other := `{"tool":"something-else","version":"1","files":[]}`
	if err := os.WriteFile(filepath.Join(out, manifestName), []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := runCLI(t, generateArgs(dir)...); r.code != 1 || !strings.Contains(r.stderr, "was not written by arkwarden-runbooks") {
		t.Errorf("exit %d: %s", r.code, r.stderr)
	}
	if b, _ := os.ReadFile(filepath.Join(out, manifestName)); string(b) != other { //nolint:gosec // a temporary file
		t.Errorf("the manifest was replaced: %s", b)
	}
}
