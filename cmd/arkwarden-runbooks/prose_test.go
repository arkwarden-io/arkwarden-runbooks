// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
)

// scripted is a backend whose answers to Expand are the errors in order, then
// a note for the first step.
type scripted struct {
	errs  []error
	calls int
}

func (s *scripted) Expand(_ context.Context, rb llm.Runbook) (map[int]string, error) {
	s.calls++
	if len(s.errs) > 0 {
		err := s.errs[0]
		s.errs = s.errs[1:]
		if err != nil {
			return map[int]string{0: "Kept note."}, err
		}
	}
	return map[int]string{0: "Note for " + rb.ID + "."}, nil
}

func proseRun(t *testing.T, b llm.Prose, extra ...string) (result, string) {
	t.Helper()
	dir := fixture(t)
	var out, errb bytes.Buffer
	c := newCLI(&out, &errb, func(string) string { return "" })
	c.newProse = func(string, proseLimits) (llm.Prose, error) { return b, nil }
	code := c.run(t.Context(), generateArgs(dir, append([]string{"--runbooks", "--prose", "key", "--yes"}, extra...)...))
	return result{code, out.String(), errb.String()}, filepath.Join(dir, "repo", "docs", "arkwarden")
}

func TestAFailedProseCallLeavesTheTemplatesAndTheRestOfTheRun(t *testing.T) {
	b := &scripted{errs: []error{nil, llm.ErrTruncated}}
	r, out := proseRun(t, b)
	if r.code != 0 || b.calls != 4 {
		t.Fatalf("exit %d after %d calls: %s", r.code, b.calls, r.stderr)
	}
	if !strings.Contains(r.stderr, "template steps stand alone") || !strings.Contains(r.stderr, "cut off") {
		t.Errorf("no warning:\n%s", r.stderr)
	}
	if _, err := os.Stat(filepath.Join(out, "development", "runbooks", "db-restore.md")); err != nil {
		t.Error(err)
	}
	var kept int
	_ = filepath.WalkDir(out, func(p string, d os.DirEntry, _ error) error {
		if b, err := os.ReadFile(p); err == nil && !d.IsDir() && strings.Contains(string(b), "Kept note.") { //nolint:gosec // a temporary file
			kept++
		}
		return nil
	})
	if kept != 1 {
		t.Errorf("the notes paid for before the failure are in %d runbooks, want 1", kept)
	}
}

func TestSpentBudgetStopsFurtherCallsButWritesTheDocuments(t *testing.T) {
	b := &scripted{errs: []error{nil, llm.ErrManagedBudget}}
	r, _ := proseRun(t, b)
	if r.code != 0 || b.calls != 2 || !strings.Contains(r.stderr, "no further model calls") {
		t.Errorf("exit %d after %d calls: %s", r.code, b.calls, r.stderr)
	}
}

func TestRefusedCredentialStopsTheRun(t *testing.T) {
	for _, e := range []error{llm.ErrManagedToken, llm.ErrManagedPlan, context.Canceled} {
		b := &scripted{errs: []error{e}}
		r, out := proseRun(t, b)
		if r.code != 1 || b.calls != 1 || !strings.Contains(r.stderr, e.Error()) {
			t.Errorf("%v: exit %d after %d calls: %s", e, r.code, b.calls, r.stderr)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%v: documents were written", e)
		}
	}
}

func TestEstimateOverTheCeilingIsRefusedEvenInCI(t *testing.T) {
	b := &scripted{}
	r, out := proseRun(t, b, "--max-calls", "2")
	if r.code != 1 || b.calls != 0 || !strings.Contains(r.stderr, "would exceed the ceiling") {
		t.Errorf("exit %d after %d calls: %s", r.code, b.calls, r.stderr)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("documents were written")
	}
	r, _ = proseRun(t, &scripted{}, "--max-tokens", "100")
	if r.code != 1 || !strings.Contains(r.stderr, "would exceed the ceiling") {
		t.Errorf("tokens: exit %d: %s", r.code, r.stderr)
	}
	est := runCLI(t, "estimate", "--repo", filepath.Join(fixture(t), "repo"), "--prose", "key", "--max-calls", "1")
	if est.code != 0 || !strings.Contains(est.stdout, "over the ceiling") {
		t.Errorf("estimate: exit %d: %s%s", est.code, est.stdout, est.stderr)
	}
	if r := runCLI(t, "estimate", "--prose", "key", "--max-calls", "0"); r.code != 2 {
		t.Errorf("--max-calls 0: exit %d", r.code)
	}
}
