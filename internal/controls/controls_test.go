// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package controls

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func fixture() estate.Environment {
	return estate.Environment{
		Name: "prod",
		Resources: []estate.Resource{
			{Address: "aws_s3_bucket.assets", Type: "aws_s3_bucket", Region: "eu-west-1"},
			{Address: "module.db.aws_db_instance.main", Type: "aws_db_instance", Region: "eu-west-1"},
			{Address: "module.db.aws_db_instance.replica", Type: "aws_db_instance", Region: "eu-central-1"},
			{Address: "aws_kms_key.data", Type: "aws_kms_key", Region: "eu-west-1"},
			{Address: "aws_secretsmanager_secret.api", Type: "aws_secretsmanager_secret", Region: "eu-west-1"},
			{Address: "aws_acm_certificate.site", Type: "aws_acm_certificate", Region: "us-east-1"},
			{Address: "aws_autoscaling_group.web", Type: "aws_autoscaling_group", Region: "eu-west-1"},
			{Address: "aws_vpc.main", Type: "aws_vpc", Region: "eu-west-1"},
		},
	}
}

func allIDs() []string { return slices.Clone(procedureIDs) }

func TestRenderGolden(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, fixture(), allIDs()); err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "controls.golden.md")
	if *update {
		if err := os.WriteFile(golden, buf.Bytes(), 0o644); err != nil { //nolint:gosec // test data
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden) //nolint:gosec // fixed path
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("controls.md differs from %s (run make golden and review the diff)\n--- got ---\n%s", golden, buf.String())
	}
}

func TestRenderDeterministic(t *testing.T) {
	env := fixture()
	var a, b bytes.Buffer
	if err := Render(&a, env, allIDs()); err != nil {
		t.Fatal(err)
	}
	rev := slices.Clone(env.Resources)
	slices.Reverse(rev)
	env.Resources = rev
	ids := allIDs()
	slices.Reverse(ids)
	ids = append(ids, ids[0]) // a repeated id changes nothing
	if err := Render(&b, env, ids); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Error("output depends on the order of resources or procedure ids")
	}
}

func TestRenderOmitsProcedureWithoutResources(t *testing.T) {
	env := estate.Environment{Name: "dev", Resources: []estate.Resource{
		{Address: "aws_kms_key.data", Type: "aws_kms_key"},
	}}
	var buf bytes.Buffer
	if err := Render(&buf, env, []string{"key-rotate", "db-restore"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "`aws_kms_key.data`") || strings.Contains(out, "db-restore") {
		t.Errorf("unexpected output:\n%s", out)
	}
	buf.Reset()
	if err := Render(&buf, env, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "No runbook of this environment maps to a control yet.") {
		t.Errorf("empty case not stated:\n%s", buf.String())
	}
}

func TestRenderUnknownProcedure(t *testing.T) {
	if err := Render(&bytes.Buffer{}, fixture(), []string{"nope"}); err == nil {
		t.Error("want an error for an unknown procedure id")
	}
	if err := RenderCoverage(&bytes.Buffer{}, fixture(), map[string][]string{"nope": {"x"}}); err == nil {
		t.Error("want an error for an unknown procedure id")
	}
}

func TestForCoversEveryFramework(t *testing.T) {
	if For("nope") != nil {
		t.Error("unknown procedure must give nil")
	}
	for _, id := range procedureIDs {
		seen := map[string]bool{}
		for _, c := range For(id) {
			seen[c.Framework] = true
			if c.ID == "" || c.Title == "" {
				t.Errorf("%s: control with empty id or title: %+v", id, c)
			}
		}
		for _, fw := range frameworks {
			if !seen[fw.name] {
				t.Errorf("procedure %s has no %s control", id, fw.name)
			}
		}
	}
}

func TestTableOrderAndUniqueness(t *testing.T) {
	order := map[string]int{}
	for i, fw := range frameworks {
		order[fw.name] = i
	}
	for i, en := range table {
		if _, ok := order[en.Framework]; !ok {
			t.Errorf("%s: unknown framework %q", en.ID, en.Framework)
		}
		if len(en.procedures) == 0 {
			t.Errorf("%s %s: no procedures", en.Framework, en.ID)
		}
		for _, p := range en.procedures {
			if !slices.Contains(procedureIDs, p) {
				t.Errorf("%s %s: unknown procedure %q", en.Framework, en.ID, p)
			}
		}
		if i == 0 {
			continue
		}
		prev := table[i-1]
		switch {
		case order[prev.Framework] > order[en.Framework]:
			t.Errorf("%s %s is out of framework order", en.Framework, en.ID)
		case prev.Framework == en.Framework && !naturalLess(prev.ID, en.ID):
			t.Errorf("%s: %s must come before %s", en.Framework, prev.ID, en.ID)
		}
	}
}

func TestCoversRegionFailover(t *testing.T) {
	got := Covers("region-failover", fixture())
	want := []string{"module.db.aws_db_instance.main", "module.db.aws_db_instance.replica"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNaturalLess(t *testing.T) {
	for _, c := range []struct{ a, b string }{
		{"A.5.30", "A.8.6"}, {"A.8.6", "A.8.13"}, {"Art. 9(4)(c)", "Art. 11"}, {"Art. 12", "Art. 12(4)"},
	} {
		if !naturalLess(c.a, c.b) || naturalLess(c.b, c.a) {
			t.Errorf("%q must sort before %q", c.a, c.b)
		}
	}
}

func TestRenderKeepsHostileValuesInCodeSpans(t *testing.T) {
	const hostile = "x`\n# injected\n|<b>"
	env := estate.Environment{Name: hostile, Resources: []estate.Resource{{Address: hostile + "_aws_kms_key.a", Type: "aws_kms_key"}}}
	var buf bytes.Buffer
	if err := Render(&buf, env, allIDs()); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.HasPrefix(line, "# injected") {
			t.Errorf("line %q escaped its value", line)
		}
	}
}
