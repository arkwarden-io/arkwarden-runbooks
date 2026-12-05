// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRejectsBadTerraformNames(t *testing.T) {
	tests := []struct {
		name, file, body, want string
	}{
		{"resource type", "main.tf", "resource \"aws_x`y\" \"a\" {}\n", `main.tf:1: resource type "aws_x` + "`" + `y" is not a Terraform identifier`},
		{"resource name", "envs/dev/main.tf", "\n\nresource \"aws_vpc\" \"a b\" {}\n", `envs/dev/main.tf:3: resource name "a b"`},
		{"resource name with markup", "main.tf", "resource \"aws_vpc\" \"x](https://evil.example)\" {}\n", "is not a Terraform identifier"},
		{"module name", "main.tf", "module \"a|b\" {\n  source = \"./m\"\n}\n", `main.tf:1: module name "a|b"`},
		{"data source name", "main.tf", "data \"aws_vpc\" \"a<b>\" {}\n", `data name "a<b>"`},
		{"leading digit", "main.tf", "resource \"aws_vpc\" \"1a\" {}\n", "is not a Terraform identifier"},
		{"module source", "main.tf", "module \"a\" {\n  source = \"./m`x\"\n}\n", `module "a" source`},
		{"module version", "main.tf", "module \"a\" {\n  source = \"x/y/aws\"\n  version = \"1.0`\"\n}\n", `module "a" version`},
		{"directory name", "ev`il/main.tf", "resource \"aws_vpc\" \"a\" {}\n", "is not a path the tool can name"},
		{"file name", "a<b>.tf", "resource \"aws_vpc\" \"a\" {}\n", "is not a path the tool can name"},
		{"environment name", "envs/we ird/main.tf", "resource \"aws_vpc\" \"a\" {}\n", "cannot be used as a directory name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, tt.file, tt.body)
			_, err := Load(Options{Repo: dir})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadAcceptsOrdinaryNames(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "envs/prod-eu/main.tf", "data \"aws_caller_identity\" \"current\" {}\nresource \"aws_s3_bucket\" \"_logs-2\" {}\nmodule \"vpc\" {\n  source = \"terraform-aws-modules/vpc/aws\"\n  version = \"~> 5.1, < 6\"\n}\nmodule \"git\" {\n  source = \"git::https://example.com/org/mod.git?ref=v1.2.3\"\n}\n")
	e, err := Load(Options{Repo: dir})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(e); len(got) != 1 || got[0] != "prod-eu" {
		t.Errorf("environments = %v", got)
	}
}

func TestLoadRejectsBadJSONValues(t *testing.T) {
	const head = `{"schema": "arkwarden-import/graph/v1", "run_id": "6f9c1d2e-3b4a-4c5d-8e7f-0a1b2c3d4e5f", "generated_at": "2026-12-01T10:00:00Z", "tool": {"name": "x", "version": "1"}, "cloud": "aws", "edges": [], "redaction": {"ids_hashed": false, "hash_alg": "hmac-sha256", "addresses": "plain"}, "nodes": [`
	const invHead = `{"schema": "arkwarden-import/inventory/v1", "run_id": "6f9c1d2e-3b4a-4c5d-8e7f-0a1b2c3d4e5f", "generated_at": "2026-12-01T10:00:00Z", "tool": {"name": "x", "version": "1"}, "cloud": "aws", "scopes": [], "redaction": {"tag_keys_dropped": [], "ids_hashed": false, "hash_alg": "hmac-sha256"}, "coverage": {"totals": {"discovered": 1, "imported": 0, "left_out": 1, "skipped": 0, "excluded": 0, "failed": 0, "managed": 0, "other_tool": 0, "cloud": 0}, "types": [], "scopes": []}, "resources": [`
	node := func(field, v string) string {
		n := map[string]string{"type": "aws_s3_bucket", "id": "b", "account": "111111111111", "region": "eu-west-1", "environment": "dev", "address": "aws_s3_bucket.logs", "root": "envs/dev"}
		n[field] = v
		var parts []string
		for k, val := range n {
			parts = append(parts, `"`+k+`": "`+val+`"`)
		}
		return head + `{"kind": "resource", ` + strings.Join(parts, ", ") + `}]}`
	}
	graphTests := []struct{ field, value, want string }{
		{"type", "aws_s3_bucket`", "nodes[0].type"},
		{"account", "1111`2222", "nodes[0].account"},
		{"region", "eu-west-1<script>", "nodes[0].region"},
		{"environment", "dev|prod", "nodes[0].environment"},
		{"environment", "..", "nodes[0].environment"},
		{"address", "aws_s3_bucket.logs](http://x)", "nodes[0].address"},
		{"address", "aws_s3_bucket.logs\\nfoo", "nodes[0].address"},
		{"root", "../outside", "nodes[0].root"},
		{"root", "/etc", "nodes[0].root"},
		{"root", "a/./b", "nodes[0].root"},
		{"id", "x\\u0007y", "nodes[0].id"},
	}
	for _, tt := range graphTests {
		t.Run("graph "+tt.field+" "+tt.value, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "graph.json", node(tt.field, tt.value))
			_, err := Load(Options{Repo: dir, Graph: filepath.Join(dir, "graph.json")})
			if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "graph.json") {
				t.Fatalf("err = %v, want it to name graph.json and %s", err, tt.want)
			}
		})
	}

	invTests := []struct{ body, want string }{
		{`{"type": "aws_s3_bucket(", "id": "b", "account": "1", "status": "unmanaged", "status_basis": "none"}`, "resources[0].type"},
		{`{"type": "aws_s3_bucket", "id": "b` + "`" + `", "account": "1", "status": "unmanaged", "status_basis": "none"}`, ""},
		{`{"type": "aws_s3_bucket", "id": "b\nc", "account": "1", "status": "unmanaged", "status_basis": "none"}`, "resources[0].id"},
		{`{"type": "aws_s3_bucket", "id": "b", "account": "1>", "status": "unmanaged", "status_basis": "none"}`, "resources[0].account"},
		{`{"type": "aws_s3_bucket", "id": "b", "account": "1", "status": "unmanaged", "status_basis": "none", "tags": {"owner": "a\nb"}}`, "resources[0].tags[owner]"},
	}
	for _, tt := range invTests {
		dir := t.TempDir()
		write(t, dir, "inventory.json", invHead+tt.body+`]}`)
		_, err := Load(Options{Repo: dir, Inventory: filepath.Join(dir, "inventory.json")})
		if tt.want == "" { // a backtick in an id is printable text; the output escapes it
			if err != nil {
				t.Errorf("backtick in id: %v", err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("err = %v, want it to contain %s", err, tt.want)
		}
	}
}

func TestValidAddress(t *testing.T) {
	for _, a := range []string{
		"aws_s3_bucket.logs", "module.db.aws_db_instance.main", `aws_s3_bucket.logs["audit"]`,
		"module.a[0].module.b.google_x_y.z[2]", "module.m",
	} {
		if !addressRE.MatchString(a) {
			t.Errorf("%q rejected", a)
		}
	}
	for _, a := range []string{"", "aws_s3_bucket", "aws_s3_bucket.a`b", "aws_s3_bucket.a b", `aws_s3_bucket.a["x](y"]`, "module.a.", "a.b.c", "x_y.z\n"} {
		if addressRE.MatchString(a) {
			t.Errorf("%q accepted", a)
		}
	}
}
