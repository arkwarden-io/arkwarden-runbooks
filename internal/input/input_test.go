// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

const repo = "testdata/repo"

func envByName(t *testing.T, e *estate.Estate, name string) estate.Environment {
	t.Helper()
	for _, env := range e.Environments {
		if env.Name == name {
			return env
		}
	}
	t.Fatalf("no environment %q in %v", name, names(e))
	return estate.Environment{}
}

func names(e *estate.Estate) []string {
	var n []string
	for _, env := range e.Environments {
		n = append(n, env.Name)
	}
	return n
}

func addrs(e estate.Environment) []string {
	var a []string
	for _, r := range e.Resources {
		a = append(a, r.Address)
	}
	return a
}

func TestLoadTerraformOnly(t *testing.T) {
	e, err := Load(Options{Repo: repo})
	if err != nil {
		t.Fatal(err)
	}
	if e.Cloud != "aws" {
		t.Errorf("cloud = %q, want aws", e.Cloud)
	}
	if got, want := names(e), []string{"dev", "prod"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("environments = %v, want %v", got, want)
	}
	dev := envByName(t, e, "dev")
	if !reflect.DeepEqual(dev.Roots, []string{"envs/dev"}) {
		t.Errorf("roots = %v", dev.Roots)
	}
	wantAddrs := []string{
		"aws_s3_bucket.logs",
		"aws_s3_bucket_versioning.logs",
		"module.db.aws_db_instance.main",
		"module.db.aws_db_subnet_group.main",
	}
	if got := addrs(dev); !reflect.DeepEqual(got, wantAddrs) {
		t.Errorf("resources = %v, want %v", got, wantAddrs)
	}
	db := dev.Resources[2]
	want := estate.Resource{
		Address: "module.db.aws_db_instance.main", Type: "aws_db_instance", Provider: "aws",
		File: "modules/db/main.tf", Line: 9, Module: "module.db", Root: "envs/dev",
		Names: estate.Names{Code: "main"},
	}
	if !reflect.DeepEqual(db, want) {
		t.Errorf("db = %+v, want %+v", db, want)
	}
	wantEdges := []estate.Edge{
		{From: "aws_s3_bucket_versioning.logs", To: "aws_s3_bucket.logs"},
		{From: "module.db", To: "aws_s3_bucket.logs"},
		{From: "module.db.aws_db_instance.main", To: "module.db.aws_db_subnet_group.main"},
	}
	if !reflect.DeepEqual(dev.Edges, wantEdges) {
		t.Errorf("edges = %v, want %v", dev.Edges, wantEdges)
	}
	wantMods := []estate.Module{{Address: "module.db", Source: "../../modules/db", File: "envs/dev/main.tf", Line: 17, Root: "envs/dev"}}
	if !reflect.DeepEqual(dev.Modules, wantMods) {
		t.Errorf("modules = %+v", dev.Modules)
	}
	prod := envByName(t, e, "prod")
	if len(prod.Modules) != 2 || prod.Modules[1].Source != "terraform-aws-modules/vpc/aws" || prod.Modules[1].Version != "5.1.0" || prod.Modules[1].Line != 22 {
		t.Errorf("prod modules = %+v", prod.Modules)
	}
	for _, env := range e.Environments {
		for _, r := range env.Resources {
			if strings.Contains(r.File, ".terraform") || strings.Contains(r.File, ".hidden") {
				t.Errorf("read a skipped directory: %+v", r)
			}
		}
	}
}

func TestLoadWithGraphAndInventory(t *testing.T) {
	e, err := Load(Options{Repo: repo, Graph: "testdata/graph.json", Inventory: "testdata/inventory.json"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := names(e), []string{"development", "production"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("environments = %v, want %v", got, want)
	}
	dev := envByName(t, e, "development")
	if r := dev.Resources[0]; r.Account != "111111111111" || r.Region != "eu-west-1" || r.Tags["owner"] != "platform" {
		t.Errorf("bucket = %+v", r)
	}
	if r := dev.Resources[1]; r.Account != "" || r.Tags != nil {
		t.Errorf("unlisted resource got graph data: %+v", r)
	}
	// The graph read module.db only from envs/dev, so envs/prod's copy of the
	// same module stays in production instead of joining development.
	if got, want := addrs(dev), []string{"aws_s3_bucket.logs", "aws_s3_bucket_versioning.logs", "module.db.aws_db_instance.main", "module.db.aws_db_subnet_group.main"}; !reflect.DeepEqual(got, want) {
		t.Errorf("development resources = %v, want %v", got, want)
	}
	wantDev := []estate.Omission{{Type: "aws_sqs_queue", ID: "q-1", Reason: "managed by CloudFormation", Account: "111111111111"}}
	if !reflect.DeepEqual(dev.Omitted, wantDev) {
		t.Errorf("dev omitted = %+v", dev.Omitted)
	}
	prod := envByName(t, e, "production")
	if prod.Resources[0].Account != "222222222222" || prod.Resources[0].Region != "eu-west-2" {
		t.Errorf("prod bucket = %+v", prod.Resources[0])
	}
	// b-prod is unmanaged in the inventory but the graph imported it, so only
	// the instance Import left alone is omitted.
	wantProd := []estate.Omission{{Type: "aws_instance", ID: "i-0abc", Reason: "not managed by Terraform", Account: "222222222222"}}
	if !reflect.DeepEqual(prod.Omitted, wantProd) {
		t.Errorf("prod omitted = %+v", prod.Omitted)
	}
}

func TestLoadInventoryOnlyOmissionsEverywhere(t *testing.T) {
	e, err := Load(Options{Repo: repo, Inventory: "testdata/inventory.json"})
	if err != nil {
		t.Fatal(err)
	}
	for _, env := range e.Environments {
		if len(env.Omitted) != 3 {
			t.Errorf("%s omitted = %+v, want 3", env.Name, env.Omitted)
		}
		for _, r := range env.Resources {
			if r.Tags != nil {
				t.Errorf("tags without a graph to link them: %+v", r)
			}
		}
	}
}

func TestDeterministicAndNoValues(t *testing.T) {
	o := Options{Repo: repo, Graph: "testdata/graph.json", Inventory: "testdata/inventory.json"}
	a, err := Load(o)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Load(o)
	if !reflect.DeepEqual(a, b) {
		t.Error("two loads differ")
	}
	raw, _ := json.Marshal(a)
	// Names, such as the bucket "acme-logs", are the one value kept.
	for _, secret := range []string{"do-not-record-this", "Enabled"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("estate carries attribute value %q", secret)
		}
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadTable(t *testing.T) {
	tests := []struct {
		name      string
		files     map[string]string
		wantEnvs  []string
		wantRoots []string
		wantEdges []estate.Edge
		wantCloud string
		wantErr   bool
	}{
		{
			name:      "flat repo is one default environment",
			files:     map[string]string{"main.tf": "resource \"azurerm_resource_group\" \"rg\" {}\nresource \"azurerm_storage_account\" \"sa\" {\n  resource_group_name = azurerm_resource_group.rg.name\n}\n"},
			wantEnvs:  []string{"default"},
			wantRoots: []string{"."},
			wantEdges: []estate.Edge{{From: "azurerm_storage_account.sa", To: "azurerm_resource_group.rg"}},
			wantCloud: "azure",
		},
		{
			name: "environments and vars directories",
			files: map[string]string{
				"infra/environments/stage/main.tf": "resource \"google_storage_bucket\" \"b\" {}\n",
				"infra/vars/live/main.tf":          "resource \"google_storage_bucket\" \"b\" {}\n",
			},
			wantEnvs:  []string{"live", "stage"},
			wantCloud: "google",
		},
		{
			name: "depends_on, for expressions and data are handled; data and var are not edges",
			files: map[string]string{"main.tf": `
resource "aws_vpc" "v" {}
resource "aws_subnet" "s" {
  vpc_id     = data.aws_vpc.other.id
  depends_on = [aws_vpc.v]
}
resource "aws_instance" "i" {
  tags = { for s in [aws_subnet.s] : s.id => var.x }
}
`},
			wantEnvs:  []string{"default"},
			wantEdges: []estate.Edge{{From: "aws_instance.i", To: "aws_subnet.s"}, {From: "aws_subnet.s", To: "aws_vpc.v"}},
			wantCloud: "aws",
		},
		{
			name: "nested local modules get nested addresses",
			files: map[string]string{
				"main.tf":   "module \"a\" {\n  source = \"./a\"\n}\n",
				"a/main.tf": "module \"b\" {\n  source = \"../b\"\n}\n",
				"b/main.tf": "resource \"aws_sqs_queue\" \"q\" {}\n",
			},
			wantEnvs:  []string{"default"},
			wantRoots: []string{"."},
			wantCloud: "aws",
		},
		{
			name:    "syntax error is reported",
			files:   map[string]string{"main.tf": "resource \"aws_x\" {"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for n, b := range tt.files {
				write(t, dir, n, b)
			}
			e, err := Load(Options{Repo: dir})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v", err)
			}
			if err != nil {
				return
			}
			if got := names(e); !reflect.DeepEqual(got, tt.wantEnvs) {
				t.Errorf("envs = %v, want %v", got, tt.wantEnvs)
			}
			if tt.wantCloud != "" && e.Cloud != tt.wantCloud {
				t.Errorf("cloud = %q, want %q", e.Cloud, tt.wantCloud)
			}
			if tt.wantRoots != nil && !reflect.DeepEqual(e.Environments[0].Roots, tt.wantRoots) {
				t.Errorf("roots = %v, want %v", e.Environments[0].Roots, tt.wantRoots)
			}
			if tt.wantEdges != nil && !reflect.DeepEqual(e.Environments[0].Edges, tt.wantEdges) {
				t.Errorf("edges = %v, want %v", e.Environments[0].Edges, tt.wantEdges)
			}
			if tt.name == "nested local modules get nested addresses" {
				env := e.Environments[0]
				if got := addrs(env); !reflect.DeepEqual(got, []string{"module.a.module.b.aws_sqs_queue.q"}) {
					t.Errorf("resources = %v", got)
				}
				if env.Resources[0].Module != "module.a.module.b" {
					t.Errorf("module = %q", env.Resources[0].Module)
				}
				if len(env.Modules) != 2 || env.Modules[1].Address != "module.a.module.b" {
					t.Errorf("modules = %+v", env.Modules)
				}
			}
		})
	}
}

func TestEmptyRepoIsDefault(t *testing.T) {
	e, err := Load(Options{Repo: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(e); !reflect.DeepEqual(got, []string{"default"}) {
		t.Errorf("envs = %v", got)
	}
}

func TestInvalidJSONRejected(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "graph.json", `{"schema": "arkwarden-import/graph/v1", "nodes": []}`)
	write(t, dir, "inventory.json", `{"schema": "wrong"}`)
	for _, o := range []Options{
		{Repo: dir, Graph: filepath.Join(dir, "graph.json")},
		{Repo: dir, Inventory: filepath.Join(dir, "inventory.json")},
		{Repo: dir, Graph: filepath.Join(dir, "missing.json")},
	} {
		if _, err := Load(o); err == nil {
			t.Errorf("Load(%+v) succeeded", o)
		}
	}
}

func TestDirEnv(t *testing.T) {
	for in, want := range map[string]string{
		".":                     "default",
		"envs/dev":              "dev",
		"infra/environments/qa": "qa",
		"vars/prod":             "prod",
		"envs":                  "default",
		"stacks/network":        "default",
		"envs/dev/network":      "dev",
	} {
		if got := dirEnv(in); got != want {
			t.Errorf("dirEnv(%q) = %q, want %q", in, got, want)
		}
	}
}
