// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

func byAddress(env estate.Environment) map[string]estate.Resource {
	out := map[string]estate.Resource{}
	for _, r := range env.Resources {
		out[r.Address] = r
	}
	return out
}

func TestNamesFromCode(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"main.tf": `
locals {
  app    = "shop"
  bucket = "${local.app}-assets"
}
variable "queue" { default = "jobs" }
resource "aws_s3_bucket" "a" { bucket = local.bucket }
resource "aws_sqs_queue" "q" { name = var.queue }
resource "aws_sns_topic" "t" { name = "${aws_s3_bucket.a.id}-t" }
resource "aws_lambda_function" "f" { function_name = "resize" }
resource "aws_db_instance" "d" { identifier_prefix = "secretprefix-" }
resource "aws_s3_bucket" "gen" {}
resource "aws_s3_bucket_versioning" "v" { bucket = aws_s3_bucket.a.id }
resource "aws_iam_user" "k" { name = "AKIAIOSFODNN7EXAMPLE" }
resource "aws_iam_role" "cmd" { name = "rm -rf /" }
module "m" {
  source = "./modules/m"
  name   = local.app
}
`,
		"modules/m/main.tf": `
variable "name" {}
variable "suffix" { default = "x" }
variable "hidden" {
  default   = "hush"
  sensitive = true
}
resource "google_storage_bucket" "b" { name = "${var.name}-${var.suffix}" }
resource "google_pubsub_topic" "h" { name = var.hidden }
`,
	})
	e, err := Load(Options{Repo: dir})
	if err != nil {
		t.Fatal(err)
	}
	rs := byAddress(e.Environments[0])
	for addr, want := range map[string]estate.Names{
		"aws_s3_bucket.a":                  {Code: "shop-assets"},
		"aws_sqs_queue.q":                  {SetBy: []string{"var.queue"}},
		"aws_sns_topic.t":                  {SetBy: []string{"aws_s3_bucket.a"}},
		"aws_lambda_function.f":            {Code: "resize"},
		"aws_db_instance.d":                {Generated: true},
		"aws_s3_bucket.gen":                {Generated: true},
		"aws_s3_bucket_versioning.v":       {},
		"aws_iam_user.k":                   {},
		"aws_iam_role.cmd":                 {},
		"module.m.google_storage_bucket.b": {Code: "shop-x"},
		"module.m.google_pubsub_topic.h":   {SetBy: []string{"var.hidden"}},
	} {
		if got := rs[addr].Names; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: names %+v, want %+v", addr, got, want)
		}
	}
}

func TestMovedChains(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"main.tf": `
module "new" { source = "./m" }
moved {
  from = module.old
  to   = module.mid
}
moved {
  from = module.mid
  to   = module.new
}
moved {
  from = aws_sqs_queue.a[0]
  to   = aws_sqs_queue.b
}
resource "aws_sqs_queue" "b" {}
`,
		"m/main.tf": `
resource "aws_s3_bucket" "now" {}
moved {
  from = aws_s3_bucket.then
  to   = aws_s3_bucket.now
}
`,
	})
	e, err := Load(Options{Repo: dir})
	if err != nil {
		t.Fatal(err)
	}
	rs := byAddress(e.Environments[0])
	want := []string{
		"module.mid.aws_s3_bucket.now", "module.mid.aws_s3_bucket.then",
		"module.new.aws_s3_bucket.then",
		"module.old.aws_s3_bucket.now", "module.old.aws_s3_bucket.then",
	}
	if got := rs["module.new.aws_s3_bucket.now"].Earlier; !reflect.DeepEqual(got, want) {
		t.Errorf("earlier %v, want %v", got, want)
	}
	if got := rs["aws_sqs_queue.b"].Earlier; !reflect.DeepEqual(got, []string{"aws_sqs_queue.a"}) {
		t.Errorf("earlier %v", got)
	}
}

func TestInventoryNamesAndOwners(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"envs/prod/main.tf": `
resource "aws_s3_bucket" "new" { bucket = "shop-new" }
moved {
  from = aws_s3_bucket.old
  to   = aws_s3_bucket.new
}
resource "aws_sqs_queue" "shared" { name = "shared" }
`,
		"graph.json": `{"schema":"arkwarden-import/graph/v1","run_id":"3e8f2a64-91b7-4c0d-a5e2-7d4b19c60f38","generated_at":"2026-12-03T09:14:27Z","tool":{"name":"arkwarden-import","version":"0.1.0"},"cloud":"aws","nodes":[
{"kind":"resource","type":"aws_s3_bucket","id":"shop-old","account":"111122223333","region":"eu-west-1","environment":"prod","address":"aws_s3_bucket.old","root":"envs/prod"},
{"kind":"resource","type":"aws_sqs_queue","id":"shared","account":"111122223333","region":"eu-west-1","environment":"prod","address":"aws_sqs_queue.shared","root":"envs/prod"}
],"edges":[],"redaction":{"ids_hashed":false,"hash_alg":"hmac-sha256"}}`,
		"inventory.json": `{"schema":"arkwarden-import/inventory/v1","run_id":"3e8f2a64-91b7-4c0d-a5e2-7d4b19c60f38","generated_at":"2026-12-03T09:12:51Z","tool":{"name":"arkwarden-import","version":"0.1.0"},"cloud":"aws","scopes":["111122223333"],
"resources":[
{"type":"aws_s3_bucket","id":"shop-old","name":"shop-old","account":"111122223333","status":"managed","status_basis":"state"},
{"type":"aws_sqs_queue","id":"shared","account":"111122223333","status":"unmanaged","status_basis":"none","owner":"unclear","team_hint":"web"},
{"type":"aws_iam_role","id":"sec-audit","name":"sec-audit","account":"111122223333","status":"unmanaged","status_basis":"none","owner":"team","team":"security"}
],
"redaction":{"tag_keys_dropped":[],"ids_hashed":false,"hash_alg":"hmac-sha256"},
"coverage":{"totals":{"discovered":0,"imported":0,"left_out":0,"skipped":0,"excluded":0,"failed":0,"managed":0,"other_tool":0,"cloud":0},"types":[],"scopes":[]}}`,
	})
	e, err := Load(Options{Repo: dir, Graph: filepath.Join(dir, "graph.json"), Inventory: filepath.Join(dir, "inventory.json")})
	if err != nil {
		t.Fatal(err)
	}
	env := e.Environments[0]
	rs := byAddress(env)
	b := rs["aws_s3_bucket.new"]
	if b.Names.Cloud != "shop-old" || b.Names.Code != "shop-new" || b.Names.GraphAt != "aws_s3_bucket.old" || b.Account != "111122223333" {
		t.Errorf("bucket %+v", b)
	}
	if q := rs["aws_sqs_queue.shared"]; q.Held != estate.HeldUnclear {
		t.Errorf("queue held %q", q.Held)
	}
	if got := env.Targets(); len(got) != 2 || got[0].Address != "aws_s3_bucket.new" || got[1].Address != "aws_sqs_queue.shared" {
		t.Errorf("targets %+v", got)
	}
	want := []estate.Other{
		{Type: "aws_iam_role", Name: "sec-audit", Account: "111122223333", Held: estate.HeldTeam, Team: "security"},
		{Type: "aws_sqs_queue", Name: "shared", Account: "111122223333", Held: estate.HeldUnclear, Hint: "web", Address: "aws_sqs_queue.shared"},
	}
	if !reflect.DeepEqual(env.Others, want) {
		t.Errorf("others %+v", env.Others)
	}
	if len(env.Omitted) != 0 {
		t.Errorf("omitted %+v", env.Omitted)
	}
}

// A name must not cost more to resolve than the code is long.
func TestNamesAreBounded(t *testing.T) {
	var b strings.Builder
	b.WriteString("locals {\n  l0 = \"abcdefghij\"\n  e0 = \"\"\n")
	for i := 1; i <= 15; i++ {
		fmt.Fprintf(&b, "  l%d = %q\n", i, strings.Repeat(fmt.Sprintf("${local.l%d}", i-1), 40))
		fmt.Fprintf(&b, "  e%d = %q\n", i, strings.Repeat(fmt.Sprintf("${local.e%d}", i-1), 40))
	}
	b.WriteString("}\n")
	list := "[" + strings.Repeat("1,", 200) + "1]"
	loop := "x"
	for i := range 8 {
		loop = fmt.Sprintf("%%{ for v%d in %s }%s%%{ endfor }", i, list, loop)
	}
	splat := `"x"`
	for range 8 {
		splat = fmt.Sprintf("%s[*].%s", list, "a") + "[0] == 1 ? " + splat + " : " + splat
	}
	fmt.Fprintf(&b, `
resource "aws_sqs_queue" "splat" { name = %s }
resource "aws_sqs_queue" "either" { name = local.l0 == "a" ? "b" : "c-${local.l0}" }
resource "aws_sqs_queue" "long" { name = local.l15 }
resource "aws_sqs_queue" "empty" { name = "jobs${local.e15}" }
resource "aws_sqs_queue" "loop" { name = "%s" }
`, splat, loop)
	dir := writeFiles(t, map[string]string{
		"main.tf":      b.String(),
		"more.tf.json": `{"resource":{"aws_sqs_queue":{"json":{"name":"` + loop + `"},"plain":{"name":"${local.l0}-q"}}}}`,
	})
	done := make(chan map[string]estate.Resource, 1)
	go func() {
		e, err := Load(Options{Repo: dir})
		if err != nil {
			t.Error(err)
			done <- nil
			return
		}
		done <- byAddress(e.Environments[0])
	}()
	select {
	case rs := <-done:
		for addr, want := range map[string]string{
			"aws_sqs_queue.long": "", "aws_sqs_queue.loop": "", "aws_sqs_queue.json": "",
			"aws_sqs_queue.splat": "", "aws_sqs_queue.either": "c-abcdefghij",
			"aws_sqs_queue.empty": "jobs", "aws_sqs_queue.plain": "abcdefghij-q",
		} {
			if got := rs[addr].Names.Code; got != want {
				t.Errorf("%s = %q, want %q", addr, got, want)
			}
		}
	case <-time.After(20 * time.Second):
		t.Fatal("resolving the names did not finish")
	}
}

func TestOverrideFileKeepsAVariableSensitive(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"main.tf": `module "m" { source = "./m" }`,
		"m/main.tf": `
variable "hidden" { sensitive = true }
variable "plain" { default = "first" }
resource "aws_sqs_queue" "h" { name = var.hidden }
resource "aws_sqs_queue" "p" { name = var.plain }
`,
		"m/a_override.tf": `
variable "hidden" { default = "hush" }
variable "plain" { default = "second" }
`,
	})
	e, err := Load(Options{Repo: dir})
	if err != nil {
		t.Fatal(err)
	}
	rs := byAddress(e.Environments[0])
	if got := rs["module.m.aws_sqs_queue.h"].Names.Code; got != "" {
		t.Errorf("a sensitive variable's default was kept: %q", got)
	}
	if got := rs["module.m.aws_sqs_queue.p"].Names.Code; got != "second" {
		t.Errorf("the override's default was not used: %q", got)
	}
}
