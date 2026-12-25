// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
)

// A command without permissions would leave the list on a procedure short
// without a word, and one without an expected result a step without one.
func TestEveryCommandHasPermissionsAndAnExpectedResult(t *testing.T) {
	for _, tpl := range CommandTemplates {
		if slices.Contains(HandbookTemplates, tpl) {
			continue // printed on a page, which has no steps
		}
		if len(permissions[tpl]) == 0 {
			t.Errorf("no permissions for %s", tpl)
		}
		if expected[tpl] == "" {
			t.Errorf("no expected result for %s", tpl)
		}
	}
	for _, id := range IDs() {
		if id != FindingRespond && impacts[id] == "" {
			t.Errorf("no service impact for %s", id)
		}
	}
}

// A procedure may print a command a page prints too: the check above skips
// those, so this one reads the steps.
func TestEveryStepCommandHasPermissionsAndAnExpectedResult(t *testing.T) {
	for _, env := range fixtures() {
		for _, rb := range Plan(env) {
			for _, s := range rb.Steps {
				if s.Command == "" {
					continue
				}
				tpl, ok := templateOf(s.Command)
				if !ok || len(permissions[tpl]) == 0 || expected[tpl] == "" {
					t.Errorf("%s: no permissions or expected result for %s", rb.ID, s.Command)
				}
			}
		}
	}
}

func renderOne(t *testing.T, rb Runbook) string {
	t.Helper()
	var b bytes.Buffer
	if err := Render(&b, rb, nil); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func wantAll(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}

func TestBeforeYouStartWithoutFacts(t *testing.T) {
	got := renderOne(t, planDBRestore(t, awsEnv()))
	wantAll(t, got, "## Before you start", "- Owner: Not recorded", "- Escalation: Not recorded",
		"- Last tested: Not recorded", "- Recovery targets: Not recorded", "- Service impact: ",
		"### Permissions needed", "- AWS: ", "`rds:RestoreDBInstanceToPointInTime`", "Expected: ")
	if strings.Contains(got, "Expected duration") {
		t.Error("a duration nobody supplied is printed")
	}
	if strings.Contains(got, "- Azure: ") {
		t.Error("permissions of a cloud the runbook has no command for")
	}
}

func TestBeforeYouStartWithFacts(t *testing.T) {
	env := awsEnv()
	rb := planDBRestore(t, env)
	env.Facts = &facts.Environment{
		Owner:      "payments-platform",
		Escalation: []facts.Contact{{Name: "On call", Contact: "https://example.com/oncall"}, {Name: "Head of platform"}},
		Recovery:   map[string]facts.Recovery{rb.Resources[0]: {RTO: "4h", RPO: "15m", LastTest: "2026-11-10", Result: "passed"}},
		Procedures: map[string]facts.Procedure{DBRestore: {ExpectedDuration: "2h"}},
	}
	got := renderOne(t, planDBRestore(t, env))
	wantAll(t, got, "- Owner: payments-platform",
		"- Escalation: On call (https://example.com/oncall), then Head of platform",
		"- Last tested: see the recovery targets below", "- Expected duration: 2h",
		"| 4h | 15m | 2026-11-10, passed |")
}
