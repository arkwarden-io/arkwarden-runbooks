// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadReadsTheBackendTypeOfEachRootAndNothingElse(t *testing.T) {
	repo := t.TempDir()
	for name, body := range map[string]string{
		"envs/a/main.tf":    "resource \"aws_vpc\" \"a\" {}\n",
		"envs/a/backend.tf": "terraform {\n  backend \"s3\" {\n    bucket = \"canary-bucket\"\n  }\n}\n",
		"envs/b/main.tf":    "terraform {\n  cloud {}\n}\nresource \"aws_vpc\" \"b\" {}\n",
		"envs/c/main.tf":    "resource \"aws_vpc\" \"c\" {}\n",
		"envs/d/main.tf.json": `{"terraform": {"backend": {"gcs": {"bucket": "canary"}}},
 "resource": {"google_compute_network": {"d": {}}}}`,
	} {
		p := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	est, err := Load(Options{Repo: repo})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, env := range est.Environments {
		for root, b := range env.Backends {
			got[root] = b
		}
	}
	want := map[string]string{"envs/a": "s3", "envs/b": "cloud", "envs/d": "gcs"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("backends = %v, want %v", got, want)
	}
}
