// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleSourceCredentialsReachNoOutput(t *testing.T) {
	// Built in parts, so that no scanner takes them for real.
	token := "ghp" + "_" + strings.Repeat("a1B2", 9)
	pass := "hunter" + "2pass"
	source := "git::https://user:" + pass + "@example.com/vpc.git?ref=v1&access_token=" + token
	for name, content := range map[string]string{
		"main.tf":      "module \"vpc\" {\n  source = \"" + source + "\"\n}\n",
		"main.tf.json": `{"module":{"vpc":{"source":"` + source + `"}}}`,
	} {
		repo := t.TempDir()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(repo, "docs", "arkwarden")
		r := runCLI(t, "generate", "--repo", repo, "--out", out)
		if r.code != 0 {
			t.Fatalf("%s: generate = %d: %s", name, r.code, r.stderr)
		}
		all := r.stdout + r.stderr
		for _, body := range snapshot(t, out) {
			all += body
		}
		if strings.Contains(all, pass) || strings.Contains(all, token) {
			t.Errorf("%s: a credential reached the output", name)
		}
		if !strings.Contains(all, "git::https://example.com/vpc.git?ref=v1") {
			t.Errorf("%s: the cleaned source is not in the output", name)
		}
	}
}
