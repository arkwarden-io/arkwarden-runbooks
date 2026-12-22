// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// RUN-08 and RUN-16: a passing verify says what it did not check, and keeps
// exit 0.
func TestRUN08And16VerifySaysWhatItDidNotCheck(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, map[string]string{"envs/prod/main.tf": baseProd})
	inv := filepath.Join("..", "..", "examples", "aws-with-import", "inventory.json")
	graph := filepath.Join("..", "..", "examples", "aws-with-import", "graph.json")
	if r := runCLI(t, "generate", "--repo", repo, "--inventory", inv, "--graph", graph); r.code != 0 {
		t.Fatal(r.stderr)
	}
	const omitted = "does not find a resource the documents leave out"
	for _, c := range []struct {
		name      string
		args      []string
		want, not []string
	}{
		{"neither", nil, []string{omitted, "no --inventory and no --graph given"}, nil},
		{"inventory only", []string{"--inventory", inv}, []string{omitted, "no --graph given"}, []string{"no --inventory", "not given"}},
		{"graph only", []string{"--graph", graph}, []string{omitted, "no --inventory given"}, []string{"no --graph", "not given"}},
		{"both", []string{"--inventory", inv, "--graph", graph}, []string{omitted}, []string{"no --", "given"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := ver(t, repo, c.args...)
			if r.code != 0 {
				t.Fatalf("exit %d: %s", r.code, r.stderr)
			}
			if !strings.Contains(r.stdout, "check out") {
				t.Errorf("the result line is gone:\n%s", r.stdout)
			}
			for _, w := range c.want {
				if !strings.Contains(r.stdout, w) {
					t.Errorf("no note with %q:\n%s", w, r.stdout)
				}
			}
			for _, n := range c.not {
				if strings.Contains(r.stdout, n) {
					t.Errorf("an unneeded note %q:\n%s", n, r.stdout)
				}
			}
		})
	}
}
