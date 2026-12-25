// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/verify"
)

// everyType declares one resource of each type the handbook pages know.
func everyType() string {
	var types []string
	types = slices.Concat(identityTypes, secretTypes, keyTypes, accessKeyTypes, certTypes,
		alarmTypes, checkTypes, noticeTypes, logTypes, dashboardTypes, watchedTypes)
	for _, s := range networkSections {
		types = append(types, s.types...)
	}
	slices.Sort(types)
	var b strings.Builder
	for _, t := range slices.Compact(types) {
		fmt.Fprintf(&b, "resource %q \"x\" {}\n", t)
	}
	return b.String()
}

// matches reports whether line is tpl with its holes filled.
func matches(tpl, line string, m runbook.Match) bool {
	pairs := []string{}
	for hole, values := range map[string][]string{"{root}": m.Roots, "{region}": m.Regions, "{account}": m.Accounts} {
		if len(values) > 0 {
			pairs = append(pairs, hole, values[0])
		}
	}
	pairs = append(pairs, "{region}", "<REGION>", "{account}", "<PROJECT_ID>")
	filled := strings.NewReplacer(pairs...).Replace(tpl)
	return filled == line || strings.ReplaceAll(filled, "<PROJECT_ID>", "<SUBSCRIPTION_ID>") == line
}

// pages generates the handbook pages of the one environment of a repository,
// keyed by their path in it, and fails if verify finds anything wrong.
func pages(t *testing.T, files map[string]string, written bool) map[string]string {
	t.Helper()
	repo := t.TempDir()
	for name, body := range files {
		p := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	est, err := input.Load(input.Options{Repo: repo})
	if err != nil {
		t.Fatal(err)
	}
	env := est.Environments[0]
	hb, err := input.ReadHandbook(input.Options{Repo: repo}, env.Roots)
	if err != nil {
		t.Fatal(err)
	}
	rbs := runbook.Plan(env)
	out, docs := map[string]string{}, map[string][]byte{}
	for name, body := range Handbook(env, hb, HandbookOptions{Runbooks: rbs, Written: written}) {
		out[name] = string(body)
		docs["docs/arkwarden/"+env.Name+"/"+name] = body
	}
	if written {
		for _, rb := range rbs {
			docs["docs/arkwarden/"+env.Name+"/runbooks/"+rb.ID+".md"] = []byte("# x\n")
		}
	}
	for _, p := range verify.Check(repo, env, docs) {
		t.Errorf("verify: %s", p)
	}
	return out
}

func fullRepo() map[string]string {
	return map[string]string{
		"envs/prod/main.tf": `
terraform {
  backend "s3" {}
  required_providers {
    aws = { source = "hashicorp/aws", version = "~> 6.0" }
  }
}
variable "size" {
  type        = number
  description = "Run ` + "`terraform destroy -auto-approve`" + ` [now](../../nowhere) at https://evil.example aws_vpc.other"
}
variable "key" {
  description = "password = hunter2hunter2"
  default     = "x"
}
module "all" { source = "../../modules/all" }
`,
		"envs/prod/prod.tfvars": "size = 1",
		// A second root of the environment, with no variable file.
		"dns/envs/prod/main.tf": `resource "aws_route53_zone" "y" {}`,
		"modules/all/main.tf":   everyType(),
		".github/workflows/x.yml": "name: \"`rm -rf /` | [a](b)\"\non: push\njobs:\n  a:\n    environment: aws_vpc.nothing\n" +
			"    env: { A: \"${{ secrets.KEY }}\" }\n",
	}
}

func TestHandbookPagesVerify(t *testing.T) {
	for _, written := range []bool{true, false} {
		got := pages(t, fullRepo(), written)
		var all string
		for _, name := range []string{"delivery.md", "access.md", "monitoring.md", "network.md", "maintenance.md"} {
			if got[name] == "" {
				t.Fatalf("%s was not written", name)
			}
			all += got[name]
		}
		for _, tpl := range runbook.HandbookTemplates {
			if !slices.ContainsFunc(strings.Split(all, "\n"), func(line string) bool {
				m, ok := runbook.MatchCommand(line)
				return ok && matches(tpl, line, m)
			}) {
				t.Errorf("template is on no page: %s", tpl)
			}
		}
		if strings.Contains(all, "hunter2") || strings.Contains(all, "https://evil") {
			t.Error("a credential or a live link reached a page")
		}
		if linked := strings.Contains(all, "](runbooks/"); linked != written {
			t.Errorf("runbooks written %v, linked %v", written, linked)
		}
		if again := pages(t, fullRepo(), written); fmt.Sprint(again) != fmt.Sprint(got) {
			t.Error("the pages differ between two runs")
		}
	}
}

func TestHandbookLeavesOutEmptyPages(t *testing.T) {
	got := pages(t, map[string]string{"main.tf": `resource "aws_sqs_queue" "q" {}`}, false)
	for _, name := range []string{"access.md", "monitoring.md", "network.md"} {
		if got[name] != "" {
			t.Errorf("%s has nothing to say:\n%s", name, got[name])
		}
	}
	m := got["maintenance.md"]
	if !strings.Contains(m, "drift-check") || strings.Contains(m, "secret-rotate") || strings.Contains(m, "provider-review") {
		t.Errorf("maintenance rows:\n%s", m)
	}
}

func TestMonitoringFindsTheUnwatched(t *testing.T) {
	got := pages(t, map[string]string{"main.tf": `
resource "aws_db_instance" "watched" {}
resource "aws_db_instance" "alone" {}
resource "aws_cloudwatch_metric_alarm" "cpu" { dimensions = { id = aws_db_instance.watched.id } }
`}, false)
	_, missing, ok := strings.Cut(got["monitoring.md"], "## Databases and services with no alarm")
	if !ok || !strings.Contains(missing, "aws_db_instance.alone") || strings.Contains(missing, "aws_db_instance.watched") {
		t.Errorf("monitoring:\n%s", got["monitoring.md"])
	}
}

// A variable file that Terraform does not load by itself has to be named, even
// when every variable has a default.
func TestDeliveryNamesTheVariableFile(t *testing.T) {
	for file, named := range map[string]bool{
		"prod.tfvars": true, "prod.tfvars.json": true,
		"terraform.tfvars": false, "a.auto.tfvars.json": false,
	} {
		got := pages(t, map[string]string{
			"envs/prod/main.tf": "variable \"n\" { default = 1 }\nresource \"aws_sqs_queue\" \"q\" {}",
			"envs/prod/" + file: "",
		}, false)["delivery.md"]
		if strings.Contains(got, "-var-file=") != named {
			t.Errorf("%s: named %v wanted:\n%s", file, named, got)
		}
	}
}

func TestFreeTextHoldsNoCredential(t *testing.T) {
	for _, s := range []string{
		"ASIAIOSFODNN7EXAMPLE", "DB_PASSWORD=hunter22", "db_token: abcdef", "glpat-abcdefghijklmnop1234", "AccountKey=abc123==",
		"https://hooks.slack.com/services/T0/B0/x", "eyJhbGciOi.eyJzdWIiOi.sig", "see https://x.test/a?sig=abcdef",
	} {
		if got := free(s); !strings.HasPrefix(got, "(not shown") {
			t.Errorf("free(%q) = %q", s, got)
		}
	}
	if got := free("The token bucket size"); got != "The token bucket size" {
		t.Errorf("ordinary text was changed: %q", got)
	}
}
