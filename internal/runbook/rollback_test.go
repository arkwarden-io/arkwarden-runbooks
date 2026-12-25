// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"strings"
	"testing"
)

// Someone who follows the numbered steps to the end must not undo the work.
func TestRollbackStepsAreApartFromTheSteps(t *testing.T) {
	rb := Runbook{ID: "x", Title: "X", Steps: []Step{
		{Text: "Restore it.", Address: "aws_a.one"},
		{Text: "Rollback: copy the old one back.", Address: "aws_a.one"},
		{Text: "Check it.", Address: "aws_a.one"},
		{Text: "Rollback after keeping it: import it.", Address: "aws_a.two"},
	}}
	var b strings.Builder
	if err := Render(&b, rb, nil); err != nil {
		t.Fatal(err)
	}
	_, steps, ok := strings.Cut(b.String(), "## Steps\n\n")
	steps, back, found := strings.Cut(steps, "## Rolling back\n\n")
	if !ok || !found {
		t.Fatalf("no separate section:\n%s", b.String())
	}
	if want := "1. `aws_a.one`: Restore it.\n\n2. `aws_a.one`: Check it.\n\n"; steps != want {
		t.Errorf("steps = %q, want %q", steps, want)
	}
	if !strings.Contains(back, "1. `aws_a.one`: Copy the old one back.\n\n2. `aws_a.two`: After keeping it: import it.\n") {
		t.Errorf("rolling back = %q", back)
	}

	b.Reset()
	if err := Render(&b, Runbook{ID: "x", Steps: rb.Steps[:1]}, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "Rolling back") {
		t.Error("a runbook with nothing to undo has the section")
	}
}
