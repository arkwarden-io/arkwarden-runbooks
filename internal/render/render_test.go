// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	p := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%v (run go test -update)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the golden file; run go test -update and review the diff\n--- got ---\n%s", name, got)
	}
}

func render(t *testing.T, fn func(w *bytes.Buffer) error) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := fn(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestGolden(t *testing.T) {
	cases := []struct {
		name string
		e    *estate.Estate
	}{
		{"aws-prod", awsEstate()},
		{"azure-shared", azureEstate()},
		{"empty-staging", emptyEstate()},
		{"wide", manyGroupsEstate(30)},
	}
	for _, c := range cases {
		env := c.e.Environments[0]
		t.Run(c.name, func(t *testing.T) {
			golden(t, c.name+".overview.golden", render(t, func(w *bytes.Buffer) error { return Overview(w, c.e, env) }))
			golden(t, c.name+".catalogue.golden", render(t, func(w *bytes.Buffer) error { return Catalogue(w, c.e, env) }))
		})
	}
}

// Input order must not change the output.
func TestDeterministic(t *testing.T) {
	e := awsEstate()
	env := e.Environments[0]
	rev := env
	rev.Resources = reversed(env.Resources)
	rev.Modules = reversed(env.Modules)
	rev.Omitted = reversed(env.Omitted)
	for name, fn := range map[string]func(*bytes.Buffer, estate.Environment) error{
		"overview":  func(w *bytes.Buffer, en estate.Environment) error { return Overview(w, e, en) },
		"catalogue": func(w *bytes.Buffer, en estate.Environment) error { return Catalogue(w, e, en) },
	} {
		var a, b bytes.Buffer
		if err := fn(&a, env); err != nil {
			t.Fatal(err)
		}
		if err := fn(&b, rev); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a.Bytes(), b.Bytes()) {
			t.Errorf("%s depends on input order", name)
		}
	}
}

func reversed[T any](in []T) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[len(in)-1-i] = v
	}
	return out
}

func TestAreaOf(t *testing.T) {
	for typ, want := range map[string]string{
		"aws_db_instance":                    areaDatabases,
		"aws_s3_bucket_versioning":           areaStorage,
		"aws_cloudwatch_event_rule":          areaMessaging,
		"aws_cloudwatch_log_group":           areaMonitoring,
		"aws_iam_role_policy_attachment":     areaSecurity,
		"azurerm_postgresql_flexible_server": areaDatabases,
		"azurerm_key_vault_secret":           areaSecurity,
		"google_sql_database_instance":       areaDatabases,
		"google_project_iam_member":          areaSecurity,
		"google_storage_bucket":              areaStorage,
		"aws_something_new":                  areaOther,
		"random_pet":                         areaOther,
	} {
		if got := areaOf(typ); got != want {
			t.Errorf("areaOf(%q) = %q, want %q", typ, got, want)
		}
	}
}

func TestEscape(t *testing.T) {
	if got := md.CellCode("a|b"); got != "`a\\|b`" {
		t.Errorf("cellCode pipe: %s", got)
	}
	if got := md.Code("a`b"); got != "`` a`b ``" {
		t.Errorf("inline backtick: %s", got)
	}
	if got := md.Text("x|y `z`\n*w*"); strings.ContainsAny(strings.ReplaceAll(got, `\|`, ""), "|\n") || strings.Contains(got, "`z`") {
		t.Errorf("esc left raw characters: %q", got)
	}
}

func TestFileHref(t *testing.T) {
	if got, want := fileHref("modules/db/main.tf", 7), "../../../modules/db/main.tf#L7"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got, want := fileHref("a b/(x).tf", 0), "../../../a%20b/%28x%29.tf"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestWideFoldsAndSaysSo(t *testing.T) {
	e := manyGroupsEstate(30)
	var buf bytes.Buffer
	if err := Overview(&buf, e, e.Environments[0]); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if got := strings.Count(out, "\n  n"); got > maxNodes*2+len(e.Environments[0].Edges) {
		t.Errorf("diagram has too many lines: %d", got)
	}
	if !strings.Contains(out, "11 groups (") || !strings.Contains(out, "folded into one box") {
		t.Errorf("the fold is not explained:\n%s", out)
	}
}

func TestAreaSentence(t *testing.T) {
	types := map[string]string{"db": "aws_db_instance", "s3": "aws_s3_bucket", "vpc": "aws_vpc", "kms": "aws_kms_key"}
	for name, tc := range map[string]struct {
		counts map[string]int
		want   string
	}{
		"even pair":    {map[string]int{"db": 2, "s3": 2}, "split evenly between Databases and Storage (2 each)."},
		"one area":     {map[string]int{"db": 3}, "All of it is Databases."},
		"dominant":     {map[string]int{"db": 6, "s3": 1}, "mostly Databases (6) and Storage (1)."},
		"tied leaders": {map[string]int{"vpc": 4, "db": 2, "s3": 2}, "mostly Networking (4), then Databases and Storage (2 each)."},
		"even trio":    {map[string]int{"vpc": 2, "db": 2, "s3": 2}, "split evenly across Databases, Storage and Networking (2 each)."},
		"scattered":    {map[string]int{"vpc": 3, "db": 2, "s3": 2, "kms": 2}, "spread over 4 areas, led by Networking (3)."},
	} {
		t.Run(name, func(t *testing.T) {
			var rs []estate.Resource
			for k, n := range tc.counts {
				for i := range n {
					rs = append(rs, estate.Resource{Address: fmt.Sprintf("%s.r%d", types[k], i), Type: types[k], Provider: "aws", File: "main.tf", Line: 1, Root: "."})
				}
			}
			sort.Slice(rs, func(i, j int) bool { return rs[i].Address < rs[j].Address })
			env := estate.Environment{Name: "prod", Roots: []string{"."}, Resources: rs}
			var buf bytes.Buffer
			if err := Overview(&buf, &estate.Estate{Cloud: "aws", Repo: ".", Environments: []estate.Environment{env}}, env); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(buf.String(), tc.want) {
				t.Errorf("want %q in:\n%s", tc.want, buf.String())
			}
		})
	}
}

func TestHostileValuesStayInsideTheirCodeSpans(t *testing.T) {
	const hostile = "x`\n# injected\n|<b>"
	e := &estate.Estate{Cloud: "aws"}
	env := estate.Environment{
		Name: hostile, Roots: []string{hostile},
		Resources: []estate.Resource{{Address: hostile + ".aws_s3_bucket.a", Type: "aws_s3_bucket", File: hostile, Line: 3, Account: hostile, Region: hostile, Root: hostile}},
		Modules:   []estate.Module{{Address: "module." + hostile, Source: hostile, Version: hostile, File: hostile, Root: hostile}},
		Omitted:   []estate.Omission{{Type: hostile, ID: hostile, Reason: hostile, Account: hostile}},
	}
	e.Environments = []estate.Environment{env}
	for name, out := range map[string][]byte{
		"overview":  render(t, func(w *bytes.Buffer) error { return Overview(w, e, env) }),
		"catalogue": render(t, func(w *bytes.Buffer) error { return Catalogue(w, e, env) }),
	} {
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "# injected") {
				t.Errorf("%s: line %q escaped its value", name, line)
			}
		}
	}
}

func TestOverviewNamesTheCloudOfItsOwnResources(t *testing.T) {
	e := &estate.Estate{Cloud: "azure", Repo: ".", Environments: []estate.Environment{
		{Name: "gcp", Roots: []string{"envs/gcp"}, Resources: []estate.Resource{
			{Address: "google_storage_bucket.a", Type: "google_storage_bucket", Provider: "google", File: "envs/gcp/main.tf", Root: "envs/gcp"},
		}},
	}}
	var b bytes.Buffer
	if err := Overview(&b, e, e.Environments[0]); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "is a Google Cloud environment") {
		t.Errorf("the repository's cloud was used for a Google Cloud environment:\n%s", b.String())
	}
}

func TestTagValuesCannotBecomeLinks(t *testing.T) {
	e := &estate.Estate{Cloud: "aws"}
	env := estate.Environment{
		Name: "prod",
		Resources: []estate.Resource{{
			Address: "aws_s3_bucket.a", Type: "aws_s3_bucket", File: "main.tf", Line: 3,
			Tags: map[string]string{"owner": "https://login.evil.example/reset www.evil.example", "team": "a|b `c`"},
		}},
	}
	out := string(render(t, func(w *bytes.Buffer) error { return Catalogue(w, e, env) }))
	// Each tag is one code span, which GFM never turns into a link.
	if !strings.Contains(out, "`owner=https://login.evil.example/reset www.evil.example`") ||
		!strings.Contains(out, "`` team=a\\|b `c` ``") {
		t.Errorf("tag values are not in code spans:\n%s", out)
	}
}

// The same address in two roots of one environment is two resources and two
// module calls: both are counted and drawn, and a reference joins the two ends
// in the root that holds both.
func TestSameAddressInTwoRootsIsKeptApart(t *testing.T) {
	var env estate.Environment
	env.Name = "prod"
	for _, root := range []string{"envs/a", "envs/b"} {
		env.Roots = append(env.Roots, root)
		env.Modules = append(env.Modules, estate.Module{Address: "module.db", Source: "../../modules/db", File: root + "/main.tf", Line: 1, Root: root})
		env.Resources = append(env.Resources,
			estate.Resource{Address: "module.db.aws_db_instance.main", Type: "aws_db_instance", Provider: "aws", Module: "module.db", File: "modules/db/main.tf", Root: root},
			estate.Resource{Address: "aws_s3_bucket.logs", Type: "aws_s3_bucket", Provider: "aws", File: root + "/main.tf", Root: root},
		)
	}
	env.Edges = []estate.Edge{{From: "aws_s3_bucket.logs", To: "module.db"}}
	e := &estate.Estate{Cloud: "aws", Repo: ".", Environments: []estate.Environment{env}}

	var b bytes.Buffer
	if err := Overview(&b, e, env); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if got := strings.Count(out, "| `module.db` |"); got != 2 {
		t.Errorf("%d module rows, want 2:\n%s", got, out)
	}
	if strings.Contains(out, "| 2 |") {
		t.Errorf("a module call counted the resources of the other root:\n%s", out)
	}
	if got := strings.Count(out, "module.db<br/>1 resource"); got != 2 {
		t.Errorf("%d module boxes, want 2:\n%s", got, out)
	}
	if got := strings.Count(out, " --> "); got != 2 {
		t.Errorf("%d arrows, want one per root:\n%s", got, out)
	}
	for _, line := range []string{"`module.db` in `envs/a`", "`module.db` in `envs/b`"} {
		if !strings.Contains(out, line) {
			t.Errorf("the dependencies do not name %s:\n%s", line, out)
		}
	}
}

func TestIndexSaysThatOnlySomeTypesGetRunbooks(t *testing.T) {
	const note = "Runbooks are written for some resource types only"
	runbook := Document{Path: "runbooks/db-restore.md", Title: "Restore a managed database"}
	for name, c := range map[string]struct {
		docs []Document
		want []string
	}{
		"no runbooks":     {nil, nil},
		"without mapping": {[]Document{runbook}, []string{note, "`--controls` writes the list"}},
		"with mapping": {[]Document{runbook, {Path: "controls.md", Title: "Control mapping"}},
			[]string{note, "(controls.md#what-the-runbooks-cover)"}},
	} {
		var b strings.Builder
		if err := Index(&b, estate.Environment{Name: "prod"}, IndexInput{Documents: c.docs}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(b.String(), note) != (c.want != nil) {
			t.Errorf("%s: %s", name, b.String())
		}
		for _, w := range c.want {
			if !strings.Contains(b.String(), w) {
				t.Errorf("%s: no %q in %s", name, w, b.String())
			}
		}
	}
}
