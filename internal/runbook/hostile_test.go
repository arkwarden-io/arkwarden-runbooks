// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"bytes"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// hostile tries to end a code span, start a heading and open a code block.
const hostile = "x`\n# injected\n```sh\nrm -rf /\n```|<b>"

func TestHostileValuesStayInsideTheirCodeSpans(t *testing.T) {
	env := estate.Environment{Name: "prod", Roots: []string{"envs/prod"}}
	for _, typ := range []string{"aws_db_instance", "aws_s3_bucket", "aws_kms_key"} {
		for _, region := range []string{"eu-west-1", "eu-west-2"} {
			r := res(hostile+"."+typ+".a", typ, region, hostile)
			r.Root = hostile
			env.Resources = append(env.Resources, r)
		}
	}
	rbs := Plan(env)
	if len(rbs) == 0 {
		t.Fatal("no runbooks")
	}
	for _, rb := range rbs {
		var buf bytes.Buffer
		if err := Render(&buf, rb, nil); err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(buf.String(), "\n") {
			l := strings.TrimSpace(line)
			if strings.HasPrefix(l, "# injected") || l == "rm -rf /" || strings.HasPrefix(l, "```sh") && l != "```sh" {
				t.Errorf("%s: line %q escaped its value", rb.ID, line)
			}
		}
		if n := strings.Count(buf.String(), "\n```sh\n") + strings.Count(buf.String(), "\n   ```sh\n"); n > len(rb.Steps) {
			t.Errorf("%s: %d sh blocks for %d steps", rb.ID, n, len(rb.Steps))
		}
	}
}

func TestRenderCannotBeBrokenOutOfItsFence(t *testing.T) {
	rb := Runbook{ID: DBRestore, Title: "t", Resources: []string{"a"}, Steps: []Step{{Text: "t\ninjected", Address: "a", Command: "echo ```\n# injected"}}}
	var buf bytes.Buffer
	if err := Render(&buf, rb, nil); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "\n# injected") || strings.Contains(out, "\ninjected") {
		t.Errorf("a step broke out of its place:\n%s", out)
	}
	if !strings.Contains(out, "````sh\n   echo ``` # injected\n   ````") {
		t.Errorf("fence was not widened:\n%s", out)
	}
}
