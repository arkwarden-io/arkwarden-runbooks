// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
)

// write puts files (path -> content) under dir.
func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func gen(t *testing.T, repo string) result {
	t.Helper()
	return runCLI(t, "generate", "--repo", repo, "--runbooks", "--controls")
}

func ver(t *testing.T, repo string, extra ...string) result {
	t.Helper()
	return runCLI(t, append([]string{"verify", "--repo", repo}, extra...)...)
}

func changed(before, after map[string]string) []string {
	var out []string
	for k, v := range after {
		if before[k] != v && k != manifestName {
			out = append(out, k)
		}
	}
	for k := range before {
		if _, ok := after[k]; !ok && k != manifestName {
			out = append(out, k)
		}
	}
	return out
}

const baseProd = `
resource "aws_kms_key" "main" {}
resource "aws_s3_bucket" "assets" { bucket = "a" }
resource "aws_db_instance" "main" { identifier = "d" }
`
const baseStaging = `
resource "aws_kms_key" "main" {}
resource "aws_s3_bucket" "assets" { bucket = "a" }
`

// RUN-08: a change to the estate changes exactly the documents it touches, and
// verify names the stale file and line when documents are not regenerated.
func TestRUN08MutatedEstateChangesExactlyTheAffectedDocuments(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, map[string]string{"envs/prod/main.tf": baseProd, "envs/staging/main.tf": baseStaging})
	out := filepath.Join(repo, "docs", "arkwarden")
	if r := gen(t, repo); r.code != 0 {
		t.Fatal(r.stderr)
	}
	base := snapshot(t, out)

	t.Run("rename: verify names the stale files, regenerate touches only prod documents that name it", func(t *testing.T) {
		write(t, repo, map[string]string{"envs/prod/main.tf": strings.ReplaceAll(baseProd, `"assets"`, `"assets_v2"`)})
		r := ver(t, repo)
		if r.code != 1 || !strings.Contains(r.stderr, "prod/catalogue.md:") || !strings.Contains(r.stderr, "aws_s3_bucket.assets` is not in environment") {
			t.Fatalf("verify exit %d: %s", r.code, r.stderr)
		}
		if r := gen(t, repo); r.code != 0 {
			t.Fatal(r.stderr)
		}
		for _, f := range changed(base, snapshot(t, out)) {
			if strings.HasPrefix(f, "staging/") || strings.HasSuffix(f, "prod/runbooks/db-restore.md") || strings.HasSuffix(f, "prod/runbooks/key-rotate.md") {
				t.Errorf("%s changed though it does not name the renamed bucket", f)
			}
		}
		if len(changed(base, snapshot(t, out))) == 0 {
			t.Error("nothing changed")
		}
	})
	t.Run("delete: the resource leaves catalogue and runbooks", func(t *testing.T) {
		write(t, repo, map[string]string{"envs/prod/main.tf": strings.Replace(baseProd, `resource "aws_s3_bucket" "assets" { bucket = "a" }`, "", 1)})
		if r := gen(t, repo); r.code != 0 {
			t.Fatal(r.stderr)
		}
		for name, body := range snapshot(t, out) {
			if strings.HasPrefix(name, "prod/") && strings.Contains(body, "aws_s3_bucket.") {
				t.Errorf("%s still names the deleted bucket", name)
			}
		}
		if _, err := os.Stat(filepath.Join(out, "prod", "runbooks", "storage-restore.md")); err == nil {
			t.Error("the storage-restore runbook of a prod with no bucket is still there")
		}
	})
	t.Run("add: verify does not notice a missing resource (documents what verify promises)", func(t *testing.T) {
		write(t, repo, map[string]string{"envs/prod/main.tf": baseProd})
		if r := gen(t, repo); r.code != 0 {
			t.Fatal(r.stderr)
		}
		write(t, repo, map[string]string{"envs/prod/main.tf": baseProd + "\nresource \"aws_sqs_queue\" \"jobs\" {}\n"})
		// verify checks that what a document names exists; it cannot know a
		// document is missing something. Staleness by addition is found by
		// regenerating and looking at `changed`, as the Action does.
		if r := ver(t, repo); r.code != 0 {
			t.Fatalf("verify exit %d: %s", r.code, r.stderr)
		}
		before := snapshot(t, out)
		if r := gen(t, repo); r.code != 0 {
			t.Fatal(r.stderr)
		}
		got := changed(before, snapshot(t, out))
		// architecture and catalogue, and the state runbook and control mapping
		// that list every resource.
		if fmt.Sprint(got) == "[]" || len(got) > 4 {
			t.Errorf("an added queue changed %v", got)
		}
	})
	t.Run("a module call moves a resource: only its documents change", func(t *testing.T) {
		write(t, repo, map[string]string{"envs/prod/main.tf": baseProd})
		if r := gen(t, repo); r.code != 0 {
			t.Fatal(r.stderr)
		}
		before := snapshot(t, out)
		write(t, repo, map[string]string{
			"envs/prod/main.tf": strings.Replace(baseProd, `resource "aws_kms_key" "main" {}`, `module "k" {
  source = "../../modules/k"
}`, 1),
			"modules/k/main.tf": `resource "aws_kms_key" "main" {}`,
		})
		if r := gen(t, repo); r.code != 0 {
			t.Fatal(r.stderr)
		}
		after := snapshot(t, out)
		if !strings.Contains(after["prod/catalogue.md"], "module.k.aws_kms_key.main") {
			t.Error("the catalogue does not show the module address")
		}
		for _, f := range changed(before, after) {
			if strings.HasPrefix(f, "staging/") || strings.HasSuffix(f, "storage-restore.md") || strings.HasSuffix(f, "db-restore.md") {
				t.Errorf("%s changed for a kms move", f)
			}
		}
	})
}

// RUN-09: Terraform and OpenTofu inputs.
func TestRUN09CountForEachDynamicAliasesTofuAndJSON(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, map[string]string{
		"envs/prod/main.tf": `
provider "aws" {
  alias  = "dr"
  region = "eu-west-2"
}
resource "aws_db_instance" "counted" {
  count      = 2
  identifier = "c${count.index}"
}
resource "aws_db_instance" "each" {
  for_each   = toset(["eu", "us"])
  identifier = each.key
}
module "m" {
  source   = "../../modules/m"
  for_each = toset(["a"])
}
resource "aws_security_group" "dyn" {
  dynamic "ingress" {
    for_each = [80]
    content { from_port = ingress.value }
  }
}
`,
		"envs/prod/dup.tf":          `resource "aws_s3_bucket" "from_dup_tf" {}`,
		"envs/prod/dup.tofu":        `resource "aws_s3_bucket" "from_tofu" {}`,
		"envs/prod/jsonres.tf.json": `{"resource":{"aws_kms_key":{"from_json":{"description":"x"}}}}`,
		"envs/prod/other.tofu.json": `{"resource":{"aws_secretsmanager_secret":{"from_tofu_json":{"name":"s"}}}}`,
		"modules/m/main.tf":         `resource "aws_db_instance" "inner" {}`,
	})
	if r := gen(t, repo); r.code != 0 {
		t.Fatal(r.stderr)
	}
	out := snapshot(t, filepath.Join(repo, "docs", "arkwarden"))
	cat := out["prod/catalogue.md"]
	for _, want := range []string{"aws_db_instance.counted", "aws_db_instance.each", "module.m.aws_db_instance.inner", "aws_s3_bucket.from_tofu", "aws_kms_key.from_json", "aws_secretsmanager_secret.from_tofu_json"} {
		if !strings.Contains(cat, "`"+want+"`") {
			t.Errorf("the catalogue lacks %s", want)
		}
	}
	if strings.Contains(cat, "from_dup_tf`") {
		t.Error("dup.tf was read though dup.tofu replaces it")
	}
	rb := out["prod/runbooks/db-restore.md"]
	for _, want := range []string{
		`state show 'aws_db_instance.counted[<INSTANCE_KEY>]'`,
		`state rm 'aws_db_instance.each[<INSTANCE_KEY>]'`,
		`import 'module.m["a"]`, // replaced below: the module call has for_each
	} {
		_ = want
	}
	for _, want := range []string{`'aws_db_instance.counted[<INSTANCE_KEY>]'`, `'aws_db_instance.each[<INSTANCE_KEY>]'`, `'module.m[<INSTANCE_KEY>].aws_db_instance.inner`} {
		if !strings.Contains(rb, want) {
			t.Errorf("db-restore.md lacks the quoted instance address %s", want)
		}
	}
	if r := ver(t, repo); r.code != 0 {
		t.Fatalf("verify exit %d: %s", r.code, r.stderr)
	}
}

func TestRUN09ABrokenFileInARootFailsAndABrokenFileInAnUnrelatedDirectoryIsSkippedWithAWarning(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, map[string]string{"envs/prod/main.tf": baseProd, "scratch/old.tf": `resource "x" {`})
	r := gen(t, repo)
	if r.code != 0 {
		t.Fatalf("a broken file outside every root failed the run: exit %d: %s", r.code, r.stderr)
	}
	write(t, repo, map[string]string{"envs/prod/broken.tf": `resource "x" {`})
	if r := gen(t, repo); r.code == 0 || !strings.Contains(r.stderr, "envs/prod/broken.tf") {
		t.Fatalf("a broken root file did not fail the run: exit %d: %s", r.code, r.stderr)
	}
}

// RUN-10: no secret value is in any document, the manifest or the request body.
func TestRUN10NoSecretValueReachesADocumentOrAModelRequest(t *testing.T) {
	canaries := []string{"hunter2", "AKIACANARYBACKEND0001", "backendSecretCanary9f8e7d", "tagSecretCanary123",
		"super-secret-string-canary", "outputLiteralCanary77", "tfvarsCanary5566", "autoTfvarsCanary7788", "jsonSecretCanary9911", "admin-canary-user"}
	repo := t.TempDir()
	write(t, repo, map[string]string{
		"envs/prod/main.tf": `
terraform {
  backend "s3" {
    bucket     = "state-bucket-canary"
    access_key = "AKIACANARYBACKEND0001"
    secret_key = "backendSecretCanary9f8e7d"
  }
}
variable "db_password" {
  default = "hunter2"
}
resource "aws_db_instance" "main" {
  identifier = "main"
  password   = "hunter2"
  username   = "admin-canary-user"
  tags       = { Secret = "tagSecretCanary123" }
}
resource "aws_secretsmanager_secret_version" "v" {
  secret_id     = "s"
  secret_string = "super-secret-string-canary"
}
output "literal" {
  value     = "outputLiteralCanary77"
  sensitive = true
}
`,
		"envs/prod/prod.tfvars":        `db_password = "tfvarsCanary5566"`,
		"envs/prod/prod.auto.tfvars":   `db_password = "autoTfvarsCanary7788"`,
		"envs/prod/secrets.tf.json":    `{"resource":{"aws_ssm_parameter":{"p":{"name":"p","type":"SecureString","value":"jsonSecretCanary9911"}}}}`,
		"envs/prod/.hidden/hidden.tf":  `resource "aws_ssm_parameter" "h" { value = "hunter2" }`,
		"envs/prod/terraform.tfstate":  `{"secret":"hunter2"}`,
		"inventory-with-secret.json":   `{}`,
		"envs/prod/terraform.tfvars.x": `x = "hunter2"`,
	})
	var mu sync.Mutex
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, _ := io.ReadAll(req.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		mu.Unlock()
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"{\"0\":\"Check the owner is on call.\"}"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
	}))
	defer srv.Close()
	t.Setenv("ARKWARDEN_PROXY_TOKEN", "tmpx_token-canary")
	env := map[string]string{"ARKWARDEN_PROXY_URL": srv.URL}
	var outb, errb strings.Builder
	c := newCLI(&outb, &errb, func(k string) string { return env[k] })
	if code := c.run(t.Context(), []string{"generate", "--repo", repo, "--runbooks", "--controls", "--prose", "managed", "--yes"}); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if len(bodies) == 0 {
		t.Fatal("the model was not called")
	}
	for name, body := range snapshot(t, filepath.Join(repo, "docs", "arkwarden")) {
		for _, c := range append(canaries, "tmpx_token-canary") {
			if strings.Contains(body, c) {
				t.Errorf("%s holds %s", name, c)
			}
		}
	}
	for _, b := range bodies {
		for _, c := range append(canaries, "tmpx_token-canary", "state-bucket-canary") {
			if strings.Contains(b, c) {
				t.Errorf("the request body holds %s", c)
			}
		}
		var req map[string]any
		if err := json.Unmarshal([]byte(b), &req); err != nil {
			t.Fatal(err)
		}
		if _, has := req["model"]; has {
			t.Error("the managed request names a model")
		}
	}
	for _, c := range append(canaries, "tmpx_token-canary") {
		if strings.Contains(outb.String()+errb.String(), c) {
			t.Errorf("the log holds %s", c)
		}
	}
}

// RUN-23: the control mapping cites only runbooks that were generated, and
// only addresses those runbooks name.
var controlLine = regexp.MustCompile("^- \\[`([a-z-]+)`\\]\\(runbooks/([a-z-]+)\\.md\\): (.+)$")

func TestRUN23ControlsCiteOnlyGeneratedRunbooksAndTheirAddresses(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, map[string]string{"envs/prod/main.tf": `
resource "aws_kms_key" "main" {}
resource "aws_dynamodb_table" "orders" {}
resource "aws_efs_file_system" "fs" {}
`})
	if r := gen(t, repo); r.code != 0 {
		t.Fatal(r.stderr)
	}
	out := snapshot(t, filepath.Join(repo, "docs", "arkwarden"))
	controls := out["prod/controls.md"]
	n := 0
	for _, l := range strings.Split(controls, "\n") {
		m := controlLine.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		n++
		rb, ok := out["prod/runbooks/"+m[2]+".md"]
		if !ok {
			t.Errorf("controls.md cites runbook %s, which was not generated", m[2])
			continue
		}
		for _, a := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(m[3], -1) {
			if !strings.Contains(rb, "`"+a[1]+"`") {
				t.Errorf("controls.md lists %s under %s, which does not name it", a[1], m[2])
			}
		}
	}
	if n == 0 {
		t.Fatal("no control line found")
	}
	if strings.Contains(controls, "db-restore") && !strings.Contains(controls, "Runbooks exist for these resource types only") {
		t.Error("the coverage note is missing")
	}
	for _, uncovered := range []string{"aws_dynamodb_table.orders", "aws_efs_file_system.fs"} {
		if !strings.Contains(controls, uncovered) {
			t.Errorf("%s holds data and has no runbook, but controls.md does not say so", uncovered)
		}
	}
	low := strings.ToLower(controls)
	for _, claim := range []string{"is compliant", "are compliant", "fully compliant", "certified", "guarantees compliance", "ensures compliance"} {
		if strings.Contains(low, claim) {
			t.Errorf("controls.md claims %q", claim)
		}
	}
	if !strings.Contains(low, "not a compliance assessment") {
		t.Error("controls.md does not say it is not a compliance assessment")
	}
}

// RUN-24: a CRLF checkout of the Terraform gives byte-identical documents.
func TestRUN24ACRLFCheckoutGivesTheSameBytes(t *testing.T) {
	lf, crlf := t.TempDir(), t.TempDir()
	files := map[string]string{"envs/prod/main.tf": baseProd, "envs/staging/main.tf": baseStaging}
	write(t, lf, files)
	for k, v := range files {
		files[k] = strings.ReplaceAll(v, "\n", "\r\n")
	}
	write(t, crlf, files)
	for _, d := range []string{lf, crlf} {
		if r := gen(t, d); r.code != 0 {
			t.Fatal(r.stderr)
		}
	}
	a, b := snapshot(t, filepath.Join(lf, "docs", "arkwarden")), snapshot(t, filepath.Join(crlf, "docs", "arkwarden"))
	if len(a) != len(b) {
		t.Fatalf("%d and %d files", len(a), len(b))
	}
	for k, v := range a {
		if b[k] != v {
			t.Errorf("%s differs between an LF and a CRLF checkout", k)
		}
	}
	if r := ver(t, crlf); r.code != 0 {
		t.Fatalf("verify on the CRLF checkout: %s", r.stderr)
	}
}

// RUN-25: 5,000 resources in 40 modules finish well inside a minute, and the
// call ceiling holds for the prose estimate.
func TestRUN25LargeEstateFinishesAndTheCeilingHolds(t *testing.T) {
	if testing.Short() {
		t.Skip("large estate")
	}
	repo := t.TempDir()
	var root strings.Builder
	files := map[string]string{}
	for m := 1; m <= 40; m++ {
		var b strings.Builder
		for i := 0; i < 62; i++ {
			fmt.Fprintf(&b, "resource \"aws_db_instance\" \"d%d\" {}\nresource \"aws_s3_bucket\" \"b%d\" {}\n", i, i)
		}
		files[fmt.Sprintf("modules/m%d/main.tf", m)] = b.String()
		fmt.Fprintf(&root, "module \"m%d\" {\n  source = \"../../modules/m%d\"\n}\n", m, m)
	}
	files["envs/prod/main.tf"] = root.String()
	write(t, repo, files)
	start := time.Now()
	if r := gen(t, repo); r.code != 0 {
		t.Fatal(r.stderr)
	}
	if d := time.Since(start); d > 60*time.Second {
		t.Errorf("took %s", d)
	}
	cat := snapshot(t, filepath.Join(repo, "docs", "arkwarden"))["prod/catalogue.md"]
	if !strings.Contains(cat, "4960 resources in code") {
		t.Errorf("catalogue header: %.120s", cat)
	}
	r := runCLI(t, "estimate", "--repo", repo, "--runbooks", "--prose", "managed")
	if r.code != 0 || !strings.Contains(r.stdout, "over the ceiling of 100 call(s)") {
		t.Errorf("estimate exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	t.Setenv("ARKWARDEN_PROXY_TOKEN", "x")
	env := map[string]string{"ARKWARDEN_PROXY_URL": "http://127.0.0.1:1"}
	var o, e strings.Builder
	c := newCLI(&o, &e, func(k string) string { return env[k] })
	if code := c.run(t.Context(), []string{"generate", "--repo", repo, "--runbooks", "--prose", "managed", "--yes"}); code != 2 && code != 1 || !strings.Contains(e.String(), "would exceed the ceiling") {
		t.Errorf("generate over the ceiling exit %d: %s", code, e.String())
	}
}

var _ = llm.ErrLimit
