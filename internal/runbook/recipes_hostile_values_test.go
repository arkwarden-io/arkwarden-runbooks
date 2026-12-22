// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"bytes"
	"sort"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// RUN-22: hostile values reach every cloud's recipes, not only three AWS types.
// The values try to end a code span, start a heading, open a fence and, in a
// command, run a second command.
const hostileShell = "x; touch /tmp/pwned #`$(id)`\n# injected"

func hostileEnvFor(cloudPrefix string) estate.Environment {
	env := estate.Environment{Name: "prod", Roots: []string{"envs/prod"}}
	types := map[string]bool{}
	for _, ts := range CoveredTypes() {
		for _, typ := range ts {
			if strings.HasPrefix(typ, cloudPrefix) {
				types[typ] = true
			}
		}
	}
	sorted := make([]string, 0, len(types))
	for typ := range types {
		sorted = append(sorted, typ)
	}
	sort.Strings(sorted)
	for _, typ := range sorted {
		for i, region := range []string{hostileShell + "1", hostileShell + "2"} { // two regions so region-failover is planned
			addr := typ + `.n` + string(rune('a'+i)) + `["` + hostileShell + `"]`
			r := res(addr, typ, region, hostileShell)
			r.Root = hostileShell
			r.Instance = addr
			env.Resources = append(env.Resources, r)
		}
	}
	return env
}

func TestHostileValuesCannotBreakOutOfAnyCloudsRunbooks(t *testing.T) {
	for _, cloud := range []string{"aws_", "azurerm_", "google_"} {
		t.Run(cloud, func(t *testing.T) {
			rbs := Plan(hostileEnvFor(cloud))
			if len(rbs) < 5 {
				t.Fatalf("%s: only %d runbooks planned", cloud, len(rbs))
			}
			for _, rb := range rbs {
				var buf bytes.Buffer
				if err := Render(&buf, rb, nil); err != nil {
					t.Fatal(err)
				}
				out := buf.String()
				fenced := false
				for _, line := range strings.Split(out, "\n") {
					l := strings.TrimSpace(line)
					if strings.HasPrefix(l, "```") {
						fenced = !fenced
						continue
					}
					if !fenced && (strings.HasPrefix(l, "# injected") || strings.HasPrefix(l, "touch /tmp/pwned")) {
						t.Errorf("%s/%s: %q escaped its value", cloud, rb.ID, line)
					}
					if fenced {
						if strings.HasPrefix(l, "# injected") {
							t.Errorf("%s/%s: injected comment line inside a command block: %q", cloud, rb.ID, line)
						}
						if bad := unquotedMetachar(l); bad != "" {
							t.Errorf("%s/%s: command runs more than it names (%s outside quotes): %q", cloud, rb.ID, bad, l)
						}
					}
				}
				if strings.Contains(out, "<script") || strings.Contains(out, "<img") {
					t.Errorf("%s/%s: HTML in output", cloud, rb.ID)
				}
			}
		})
	}
}

// unquotedMetachar returns the shell metacharacter found outside quotes, or "".
// Template placeholders such as <DB_INSTANCE_ID> are not metacharacters here.
func unquotedMetachar(line string) string {
	var inS, inD bool
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case inS:
			if c == '\'' {
				inS = false
			}
		case inD:
			if c == '"' {
				inD = false
			} else if c == '`' || (c == '$' && i+1 < len(line) && line[i+1] == '(') {
				return string(c)
			}
		case c == '\'':
			inS = true
		case c == '"':
			inD = true
		case c == ';' || c == '`' || c == '&' || c == '|':
			return string(c)
		case c == '$' && i+1 < len(line) && line[i+1] == '(':
			return "$("
		}
	}
	return ""
}

func TestUnquotedMetacharDetectorSeesAnInjection(t *testing.T) {
	for line, want := range map[string]string{
		"aws s3api head-object --bucket x; id":      ";",
		"aws s3api head-object --bucket $(id)":      "$(",
		"aws s3api head-object --bucket 'x; id'":    "",
		`aws x --query "A[?B=='c']" --region 'a;b'`: "",
		"gcloud x `id`": "`",
	} {
		if got := unquotedMetachar(line); got != want {
			t.Errorf("%q: got %q want %q", line, got, want)
		}
	}
}
