// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

var handbookRepo = map[string]string{
	"envs/prod/main.tf": `
terraform {
  required_version = ">= 1.9"
  required_providers {
    aws = { source = "hashicorp/aws", version = "~> 6.0" }
  }
  backend "s3" {
    bucket = "bucket-canary"
    key    = "key-canary"
  }
}

variable "region" {
  type        = string
  description = "Where it runs."
  default     = "default-canary"
}

variable "settings" {
  type      = object({ name = string, size = optional(number, 4242) })
  sensitive = true
}

module "db" {
  source = "../../modules/db"
}

module "watch" {
  source = "../../modules/watch"
  target = module.db.id
}

module "ext" {
  source = "terraform-aws-modules/ecs/aws"
  secret = aws_secretsmanager_secret.api.arn
}

resource "aws_secretsmanager_secret" "api" {}

data "aws_iam_policy_document" "p" {
  statement {
    resources = [aws_secretsmanager_secret.api.arn]
  }
}

resource "aws_iam_role_policy" "p" {
  policy = data.aws_iam_policy_document.p.json
}
`,
	"envs/prod/.terraform.lock.hcl": `
provider "registry.terraform.io/hashicorp/aws" {
  version     = "6.12.0"
  constraints = "~> 6.0"
  hashes      = ["h1:hash-canary"]
}
`,
	"envs/prod/prod.tfvars": `region = "tfvars-canary"`,
	"modules/db/main.tf": `
resource "aws_db_instance" "this" {}
output "id" { value = aws_db_instance.this.identifier }
`,
	"modules/watch/main.tf": `
variable "target" { type = string }
locals { id = var.target }
resource "aws_cloudwatch_metric_alarm" "cpu" {
  dimensions = { DBInstanceIdentifier = local.id }
}
`,
}

func TestReadHandbookRoots(t *testing.T) {
	dir := writeFiles(t, handbookRepo)
	hb, err := ReadHandbook(Options{Repo: dir}, []string{"envs/prod"})
	if err != nil {
		t.Fatal(err)
	}
	r := hb.Roots["envs/prod"]
	if r.Backend != "s3" || r.LockFile != "envs/prod/.terraform.lock.hcl" {
		t.Errorf("backend %q lock %q", r.Backend, r.LockFile)
	}
	if len(r.Engine) != 1 || r.Engine[0].Value != ">= 1.9" || r.Engine[0].File != "envs/prod/main.tf" {
		t.Errorf("engine %+v", r.Engine)
	}
	want := []Provider{{Source: "hashicorp/aws", Constraints: []string{"~> 6.0"}, Locked: "6.12.0"}}
	if !reflect.DeepEqual(r.Providers, want) {
		t.Errorf("providers %+v", r.Providers)
	}
	if len(r.Variables) != 2 {
		t.Fatalf("variables %+v", r.Variables)
	}
	reg, set := r.Variables[0], r.Variables[1]
	if reg.Name != "region" || reg.Required || reg.Type != "string" || reg.Description != "Where it runs." {
		t.Errorf("region %+v", reg)
	}
	if set.Name != "settings" || !set.Required || !set.Sensitive || set.Type != "object({ name = string, size = optional(number) })" {
		t.Errorf("settings %+v", set)
	}
	if !reflect.DeepEqual(r.VarFiles, []string{"envs/prod/prod.tfvars"}) {
		t.Errorf("var files %v", r.VarFiles)
	}
	refs := map[string][]string{
		// through a module output, a module variable and a local
		"module.db.aws_db_instance.this": {"module.watch.aws_cloudwatch_metric_alarm.cpu"},
		// through a data source, and into a module from a registry
		"aws_secretsmanager_secret.api": {"aws_iam_role_policy.p", "module.ext"},
	}
	if !reflect.DeepEqual(r.Referrers, refs) {
		t.Errorf("referrers %v", r.Referrers)
	}
	if !reflect.DeepEqual(r.External, []string{"module.ext"}) {
		t.Errorf("external %v", r.External)
	}
	if s := fmt.Sprintf("%+v", r); strings.Contains(s, "canary") || strings.Contains(s, "4242") {
		t.Errorf("a value was kept: %s", s)
	}
}

func TestReadPipelines(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		".github/workflows/deploy.yml": `
name: Deploy
on:
  push:
    branches: [main]
  schedule:
    - cron: "0 3 * * 1"
  workflow_dispatch:
jobs:
  apply:
    environment: { name: production }
    env:
      TOKEN: ${{ secrets.DEPLOY_TOKEN }}
      OTHER: ${{ secrets['ROLE_ARN'] }}
      PLAIN: value-canary
    steps:
      - run: echo secrets.NOT_AN_EXPRESSION
  call:
    uses: ./.github/workflows/x.yml
    secrets: inherit
`,
		".gitlab-ci.yml": `
.base: &base
  environment: staging
deploy:
  <<: *base
  script: ["deploy $DEPLOY_KEY $CI_JOB_TOKEN $REGION"]
  rules:
    - if: $CI_COMMIT_BRANCH == "main"
`,
		"azure-pipelines.yml": `
trigger: [main]
variables:
  - group: prod-secrets
stages:
  - jobs:
      - deployment: d
        environment: prod.vm
        steps:
          - script: deploy --key $(API_KEY) --dir $(Build.SourcesDirectory)
`,
		".github/workflows/bomb.yml": "a: &a [x,x,x,x,x,x,x,x,x]\nb: &b [*a,*a,*a,*a,*a,*a,*a,*a,*a]\nc: &c [*b,*b,*b,*b,*b,*b,*b,*b,*b]\nd: &d [*c,*c,*c,*c,*c,*c,*c,*c,*c]\ne: &e [*d,*d,*d,*d,*d,*d,*d,*d,*d]\nf: &f [*e,*e,*e,*e,*e,*e,*e,*e,*e]\ng: &g [*f,*f,*f,*f,*f,*f,*f,*f,*f]\nh: [*g,*g,*g,*g,*g,*g,*g,*g,*g]\n",
		".github/workflows/loop.yml": "on: push\njobs: &j\n  a: *j\n",
		".github/workflows/big.yml":  "on: push\n#" + strings.Repeat("x", maxPipelineBytes),
		".github/workflows/bad.yml":  "on: [push\n",
	})
	hb, err := ReadHandbook(Options{Repo: dir}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Pipeline{}
	for _, p := range hb.Pipelines {
		got[p.File] = p
	}
	gh := got[".github/workflows/deploy.yml"]
	want := Pipeline{
		File: ".github/workflows/deploy.yml", System: "GitHub Actions", Name: "Deploy",
		Triggers:     []string{"push (branches: main)", "schedule (0 3 * * 1)", "workflow_dispatch"},
		Environments: []string{"production"}, Secrets: []string{"DEPLOY_TOKEN", "ROLE_ARN"}, InheritsSecrets: true,
	}
	if !reflect.DeepEqual(gh, want) {
		t.Errorf("github %+v", gh)
	}
	gl := got[".gitlab-ci.yml"]
	if !reflect.DeepEqual(gl.Environments, []string{"staging"}) || !reflect.DeepEqual(gl.Secrets, []string{"DEPLOY_KEY"}) ||
		!reflect.DeepEqual(gl.Triggers, []string{`rule: $CI_COMMIT_BRANCH == "main"`}) {
		t.Errorf("gitlab %+v", gl)
	}
	az := got["azure-pipelines.yml"]
	if !reflect.DeepEqual(az.Triggers, []string{"push (main)"}) || !reflect.DeepEqual(az.Environments, []string{"prod"}) ||
		!reflect.DeepEqual(az.Secrets, []string{"API_KEY"}) || !reflect.DeepEqual(az.Groups, []string{"prod-secrets"}) {
		t.Errorf("azure %+v", az)
	}
	for _, f := range []string{"bomb", "loop", "big", "bad"} {
		if got[".github/workflows/"+f+".yml"].Unread == "" {
			t.Errorf("%s was not refused: %+v", f, got[".github/workflows/"+f+".yml"])
		}
	}
	if s := fmt.Sprintf("%+v", hb.Pipelines); strings.Contains(s, "canary") {
		t.Errorf("a value was kept: %s", s)
	}
}
