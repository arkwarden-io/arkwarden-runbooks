// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadReadsJSONSyntaxAndTofuFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "envs/prod/cdk.tf.json", `{
  "//": {"metadata": {"version": "0.20"}},
  "resource": {"aws_s3_bucket": {"data": {"bucket": "x"}}, "aws_db_instance": {"main": {"count": 2, "bucket": "${aws_s3_bucket.data.id}"}}},
  "module": {"net": {"source": "../../modules/net"}},
  "variable": {"v": {"default": 1}}
}`)
	write(t, dir, "envs/prod/extra.tofu", "resource \"aws_kms_key\" \"k\" {}\n")
	write(t, dir, "envs/prod/both.tf", "resource \"aws_sqs_queue\" \"old\" {}\n")
	write(t, dir, "envs/prod/both.tofu", "resource \"aws_sqs_queue\" \"new\" {}\n")
	write(t, dir, "modules/net/main.tf.json", `{"resource": {"aws_vpc": {"main": {}}}}`)
	e, err := Load(Options{Repo: dir, Warn: &bytes.Buffer{}})
	if err != nil {
		t.Fatal(err)
	}
	prod := envByName(t, e, "prod")
	want := []string{"aws_db_instance.main", "aws_kms_key.k", "aws_s3_bucket.data", "aws_sqs_queue.new", "module.net.aws_vpc.main"}
	if got := addrs(prod); !reflect.DeepEqual(got, want) {
		t.Errorf("resources = %v, want %v", got, want)
	}
	if len(prod.Edges) != 1 || prod.Edges[0].From != "aws_db_instance.main" || prod.Edges[0].To != "aws_s3_bucket.data" {
		t.Errorf("edges = %+v", prod.Edges)
	}
	for _, r := range prod.Resources {
		if r.Address == "aws_db_instance.main" && r.Instance != "aws_db_instance.main[<INSTANCE_KEY>]" {
			t.Errorf("a count resource's instance = %q", r.Instance)
		}
		if r.Address == "aws_kms_key.k" && r.Instance != "" {
			t.Errorf("a plain resource has no instance form, got %q", r.Instance)
		}
	}
}

func TestInstanceAddressMarksCountAndForEachSegments(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.tf", `
module "db" {
  source   = "./db"
  for_each = toset(["a", "b"])
}
module "plain" {
  source = "./db"
}
resource "aws_s3_bucket" "b" {
  count = 2
}
`)
	write(t, dir, "db/main.tf", "resource \"aws_db_instance\" \"main\" {}\nresource \"aws_db_instance\" \"many\" {\n  for_each = {}\n}\n")
	e, err := Load(Options{Repo: dir})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range e.Environments[0].Resources {
		got[r.Address] = r.Instance
	}
	want := map[string]string{
		"aws_s3_bucket.b":                   "aws_s3_bucket.b[<INSTANCE_KEY>]",
		"module.db.aws_db_instance.main":    "module.db[<INSTANCE_KEY>].aws_db_instance.main",
		"module.db.aws_db_instance.many":    "module.db[<INSTANCE_KEY>].aws_db_instance.many[<INSTANCE_KEY>]",
		"module.plain.aws_db_instance.main": "",
		"module.plain.aws_db_instance.many": "module.plain.aws_db_instance.many[<INSTANCE_KEY>]",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("instances = %v, want %v", got, want)
	}
}

func TestUnusableFilesAreSkippedWithAWarning(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "envs/prod/main.tf", "resource \"aws_s3_bucket\" \"b\" {}\n")
	write(t, dir, "templates/{{cookiecutter.name}}/main.tf", "resource \"aws_s3_bucket\" \"t\" {}\n")
	write(t, dir, "tests/broken/main.tf", "resource \"aws_x\" {")
	var warn bytes.Buffer
	e, err := Load(Options{Repo: dir, Warn: &warn})
	if err != nil {
		t.Fatal(err)
	}
	if got := addrs(envByName(t, e, "prod")); !reflect.DeepEqual(got, []string{"aws_s3_bucket.b"}) {
		t.Errorf("resources = %v", got)
	}
	out := warn.String()
	if !strings.Contains(out, "cookiecutter") || !strings.Contains(out, "tests/broken/main.tf") {
		t.Errorf("each skipped file should be named in the warnings:\n%s", out)
	}
}

func TestUnreadableFileInARootOrModuleFails(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"root":   {"main.tf": "resource \"aws_s3_bucket\" \"b\" {}\n", "bad.tf": "resource {"},
		"module": {"main.tf": "module \"m\" {\n  source = \"./m\"\n}\n", "m/main.tf": "resource \"aws_s3_bucket\" \"b\" {}\n", "m/bad.tf": "resource {"},
		"only":   {"bad.tf": "resource {"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for n, b := range files {
				write(t, dir, n, b)
			}
			if _, err := Load(Options{Repo: dir, Warn: &bytes.Buffer{}}); err == nil || !strings.Contains(err.Error(), "bad.tf") {
				t.Errorf("err = %v, want one naming bad.tf", err)
			}
		})
	}
}

func TestExcludeAndNodeModules(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.tf", "resource \"aws_s3_bucket\" \"b\" {}\n")
	write(t, dir, "fixtures/a/main.tf", "resource {")
	write(t, dir, "web/node_modules/pkg/main.tf", "resource {")
	write(t, dir, "scratch.tf", "resource {")
	var warn bytes.Buffer
	e, err := Load(Options{Repo: dir, Exclude: []string{"./fixtures/", "scratch.tf"}, Warn: &warn})
	if err != nil {
		t.Fatal(err)
	}
	if got := addrs(e.Environments[0]); !reflect.DeepEqual(got, []string{"aws_s3_bucket.b"}) {
		t.Errorf("resources = %v", got)
	}
	if warn.Len() != 0 {
		t.Errorf("excluded files are not warned about:\n%s", warn.String())
	}
	if _, err := Load(Options{Repo: dir, Exclude: []string{"[x"}}); err == nil {
		t.Error("a malformed exclude pattern should be an error")
	}
}

func TestModuleExpansionIsBounded(t *testing.T) {
	// Each level calls the next twice: 2^levels instances.
	dir := t.TempDir()
	const levels = 22
	write(t, dir, "main.tf", "module \"a\" {\n  source = \"./m1\"\n}\nmodule \"b\" {\n  source = \"./m1\"\n}\n")
	for i := 1; i < levels; i++ {
		write(t, dir, fmt.Sprintf("m%d/main.tf", i), fmt.Sprintf("module \"a\" {\n  source = \"../m%d\"\n}\nmodule \"b\" {\n  source = \"../m%d\"\n}\n", i+1, i+1))
	}
	write(t, dir, fmt.Sprintf("m%d/main.tf", levels), "resource \"aws_s3_bucket\" \"b\" {}\n")
	_, err := Load(Options{Repo: dir})
	if err == nil || !strings.Contains(err.Error(), "more than 50000") {
		t.Errorf("err = %v, want the instance cap", err)
	}
}

func TestModuleDepthIsBounded(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.tf", "module \"a\" {\n  source = \"./m1\"\n}\n")
	for i := 1; i <= maxModuleDepth+2; i++ {
		write(t, dir, fmt.Sprintf("m%d/main.tf", i), fmt.Sprintf("module \"a\" {\n  source = \"../m%d\"\n}\nresource \"aws_s3_bucket\" \"b\" {}\n", i+1))
	}
	write(t, dir, fmt.Sprintf("m%d/main.tf", maxModuleDepth+3), "resource \"aws_s3_bucket\" \"b\" {}\n")
	if _, err := Load(Options{Repo: dir}); err == nil || !strings.Contains(err.Error(), "levels deep") {
		t.Errorf("err = %v, want the depth cap", err)
	}
}

func TestModuleCyclesFail(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.tf", "module \"a\" {\n  source = \"./a\"\n}\n")
	write(t, dir, "a/main.tf", "module \"b\" {\n  source = \"../b\"\n}\n")
	write(t, dir, "b/main.tf", "module \"a\" {\n  source = \"../a\"\n}\nresource \"aws_s3_bucket\" \"b\" {}\n")
	if _, err := Load(Options{Repo: dir}); err == nil || !strings.Contains(err.Error(), "calls") {
		t.Errorf("a root that reaches a cycle: err = %v", err)
	}
	// Directories that only call each other have no root at all.
	dir = t.TempDir()
	write(t, dir, "a/main.tf", "module \"b\" {\n  source = \"../b\"\n}\n")
	write(t, dir, "b/main.tf", "module \"a\" {\n  source = \"../a\"\n}\n")
	if _, err := Load(Options{Repo: dir}); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Errorf("modules with no root: err = %v", err)
	}
}

func TestRepositoryTextCannotForgeLogLines(t *testing.T) {
	const name = "evil\n::warning::forged\x1b[31m.tf"
	dir := t.TempDir()
	write(t, dir, "envs/prod/main.tf", "resource \"aws_s3_bucket\" \"b\" {}\n")
	write(t, dir, name, "resource \"aws_s3_bucket\" \"t\" {}\n")
	var warn bytes.Buffer
	if _, err := Load(Options{Repo: dir, Warn: &warn}); err != nil {
		t.Fatal(err)
	}
	checkLines := func(what, text string) {
		t.Helper()
		if !strings.Contains(text, `evil\n::warning::forged\x1b[31m.tf`) {
			t.Errorf("%s should show the escaped name:\n%q", what, text)
		}
		for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
			if strings.HasPrefix(line, "::") || strings.ContainsAny(line, "\x1b\r") {
				t.Errorf("%s has a forged or control line %q", what, line)
			}
		}
		if strings.Count(strings.TrimRight(text, "\n"), "\n") != 0 {
			t.Errorf("%s spans several lines:\n%q", what, text)
		}
	}
	checkLines("the warning", warn.String())

	// With nothing else to read, the same file is an error, and the message is one line too.
	dir = t.TempDir()
	write(t, dir, name, "resource \"aws_s3_bucket\" \"t\" {}\n")
	_, err := Load(Options{Repo: dir, Warn: &bytes.Buffer{}})
	if err == nil {
		t.Fatal("want an error")
	}
	checkLines("the error", err.Error())

	// A parse message is escaped as well.
	if got := plain("a\r\nb\u202ec"); got != `a\r\nb\u202ec` {
		t.Errorf("plain = %q", got)
	}
}

func TestSiblingRootsInTheDefaultEnvironmentAreWarnedAbout(t *testing.T) {
	dir := t.TempDir()
	for _, root := range []string{"app", "data"} {
		if err := os.MkdirAll(filepath.Join(dir, root), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, root, "main.tf"), []byte("resource \"aws_s3_bucket\" \""+root+"\" {}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var warn bytes.Buffer
	if _, err := Load(Options{Repo: dir, Warn: &warn}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), "2 root modules share") {
		t.Errorf("warning = %q", warn.String())
	}
}
