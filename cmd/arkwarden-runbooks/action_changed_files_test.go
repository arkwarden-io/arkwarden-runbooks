// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// S-36: the "List the changed files" step runs git inside out. Files committed
// there must not be taken for a git repository whose config git then obeys.
func TestChangedFilesStepRefusesARepositoryInsideOut(t *testing.T) {
	ws := t.TempDir()
	marker := filepath.Join(t.TempDir(), "marker")
	git := exec.CommandContext(t.Context(), "git", "init", "-q", ws)
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	out := filepath.Join(ws, "docs", "arkwarden")
	for name, content := range map[string]string{
		"config":        "[core]\n\tbare = false\n\tworktree = .\n\tfsmonitor = \"touch '" + marker + "'; false\"\n",
		"HEAD":          "ref: refs/heads/main\n",
		"objects/keep":  "",
		"refs/keep":     "",
		"manifest.json": "{}\n",
	} {
		p := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	cmd := exec.CommandContext(t.Context(), "bash", "-eo", "pipefail", "-c", stepShell(t, "List the changed files"))
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "GITHUB_WORKSPACE=" + ws, "OUT=docs/arkwarden",
		"GITHUB_OUTPUT=" + filepath.Join(dir, "output"), "GITHUB_STEP_SUMMARY=" + filepath.Join(dir, "summary"),
	}
	log, err := cmd.CombinedOutput()
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Errorf("git ran a command configured by files inside out\n%s", log)
	}
	if err == nil {
		t.Errorf("the step must fail on a repository embedded in out\n%s", log)
	}
}

// S-36: the refusal holds for every git command of the step, whatever the git
// version does on its own, and keeps the settings the job already has.
func TestChangedFilesStepSetsSafeBareRepository(t *testing.T) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	ws, dir := t.TempDir(), t.TempDir()
	if out, err := exec.CommandContext(t.Context(), gitPath, "init", "-q", ws).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if err := os.Mkdir(filepath.Join(ws, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	seen := filepath.Join(dir, "seen")
	// A git that notes the two settings in force for each call, then runs.
	shim := "#!/bin/sh\necho \"$('" + gitPath + "' config --get safe.bareRepository) $('" + gitPath + "' config --get test.kept)\" >> '" + seen + "'\nexec '" + gitPath + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(shim), 0o700); err != nil { // #nosec G306 -- an executable test double
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "bash", "-eo", "pipefail", "-c", stepShell(t, "List the changed files"))
	cmd.Env = []string{
		"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + dir, "GITHUB_WORKSPACE=" + ws, "OUT=docs",
		"GITHUB_OUTPUT=" + filepath.Join(dir, "output"), "GITHUB_STEP_SUMMARY=" + filepath.Join(dir, "summary"),
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=test.kept", "GIT_CONFIG_VALUE_0=yes",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the step failed: %v: %s", err, out)
	}
	b, err := os.ReadFile(seen)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if line != "explicit yes" {
			t.Errorf("a git call ran with %q, want \"explicit yes\"", line)
		}
	}
}
