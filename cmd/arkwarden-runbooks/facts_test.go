// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
)

func writeFacts(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, facts.Name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func factsRun(t *testing.T, dir string, today string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	c := newCLI(&out, &errb, func(string) string { return "" })
	c.now = func() time.Time {
		d, err := time.Parse(time.DateOnly, today)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	code := c.run(t.Context(), append(args, "--repo", dir))
	return result{code, out.String(), errb.String()}
}

func TestInitWritesOnceAndItsFileWorks(t *testing.T) {
	for _, e := range examples {
		t.Run(e.name, func(t *testing.T) {
			dir := copyExample(t, e.name)
			path := filepath.Join(dir, facts.Name)
			_ = os.Remove(path)
			if r := factsRun(t, dir, "2026-12-25", append([]string{"init"}, e.importArgs(dir)...)...); r.code != 0 {
				t.Fatalf("init exited %d: %s", r.code, r.stderr)
			}
			first, err := os.ReadFile(path) //nolint:gosec // in the test's own directory
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(first), "recovery:") || strings.Contains(string(first), "canary") {
				t.Errorf("unexpected file:\n%s", first)
			}
			f, err := facts.Parse(first)
			if err != nil || len(f.Environments) == 0 {
				t.Fatalf("init's own file: %v", err)
			}
			e.generate(t, dir) // fails on an address that is not in the code

			writeFacts(t, dir, "environments: {}\n")
			r := factsRun(t, dir, "2026-12-25", "init")
			if r.code != exitFailed || !strings.Contains(r.stderr, "already exists") {
				t.Errorf("second init: %d %s", r.code, r.stderr)
			}
			if b, _ := os.ReadFile(path); string(b) != "environments: {}\n" { //nolint:gosec // as above
				t.Error("init changed an existing file")
			}
		})
	}
}

func TestIndexAndReview(t *testing.T) {
	dir := copyExample(t, "aws-standalone")
	_ = os.Remove(filepath.Join(dir, facts.Name))
	e := example{name: "aws-standalone"}
	bare := e.generate(t, dir)
	index := bare["prod/index.md"]
	for _, want := range []string{"Purpose: Not recorded", "- Owner: Not recorded", "[Architecture overview](architecture.md)",
		"[Resource catalogue](catalogue.md)", "[Control mapping](controls.md)", "](runbooks/db-restore.md)", "facts are not recorded"} {
		if !strings.Contains(index, want) {
			t.Errorf("index.md lacks %q:\n%s", want, index)
		}
	}

	writeFacts(t, dir, "environments:\n  prod:\n    owner: payments\n    review: { last: 2026-09-01, every: 90d }\n")
	with := e.generate(t, dir)
	if !strings.Contains(with["prod/index.md"], "- Owner: payments") || !strings.Contains(with["prod/runbooks/db-restore.md"], "- Owner: payments") {
		t.Error("the owner is not printed")
	}
	out := filepath.Join(dir, "docs", "arkwarden")
	for today, overdue := range map[string]bool{"2026-11-30": false, "2026-12-25": true} {
		r := factsRun(t, dir, today, "verify", "--out", out)
		if r.code != 0 || strings.Contains(r.stdout, "review was due on 2026-11-30") != overdue {
			t.Errorf("%s: %d %s%s", today, r.code, r.stdout, r.stderr)
		}
	}
}

func TestFactsNamingWhatIsNotInTheCode(t *testing.T) {
	dir := copyExample(t, "aws-standalone")
	e := example{name: "aws-standalone"}
	_ = os.Remove(filepath.Join(dir, facts.Name))
	e.generate(t, dir)
	writeFacts(t, dir, `environments:
  prod:
    critical: [aws_ecs_service.gone]
    recovery:
      aws_db_instance.gone: { rto: 4h }
    procedures:
      db-restor: { last_test: 2026-01-01 }
    maintenance: { cert-check: 14d }
  qa: {}
`)
	out := filepath.Join(dir, "docs", "arkwarden")
	for _, args := range [][]string{{"verify", "--out", out}, {"generate", "--out", out}} {
		r := factsRun(t, dir, "2026-12-25", args...)
		for _, want := range []string{
			facts.Name + `:3: Terraform address "aws_ecs_service.gone"`,
			facts.Name + `:5: Terraform address "aws_db_instance.gone"`,
			facts.Name + `:7: "db-restor" is not a procedure id`,
			facts.Name + `:9: environment "qa"`,
			`"cert-check" is not a maintenance task id`,
		} {
			if r.code != exitFailed || !strings.Contains(r.stderr, want) {
				t.Errorf("%s: exit %d, lacks %q:\n%s", args[0], r.code, want, r.stderr)
			}
		}
	}
	writeFacts(t, dir, "environments:\n  prod:\n    ownr: x\n")
	if r := factsRun(t, dir, "2026-12-25", "generate"); r.code != exitFailed || !strings.Contains(r.stderr, ":3: unknown key") {
		t.Errorf("unknown key: %d %s", r.code, r.stderr)
	}
}
