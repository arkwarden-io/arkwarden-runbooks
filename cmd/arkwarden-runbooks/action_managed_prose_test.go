// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// RUN-11 (the runner half): the token, generate and verify steps of action.yml
// run in order, in bash, with the built command, against a fake GitHub OIDC
// endpoint, a fake Cloud and a fake managed proxy.
func TestRUN11ManagedProseFromTheOIDCTokenToVerify(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the command")
	}
	const token, note = "tmpx_managed-canary.123", "Agree the maintenance window with the service owner first."
	var mu sync.Mutex
	var proxyCalls int
	var minted string
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()
	mux.HandleFunc("/oidc", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("audience") != "arkwarden-api" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"value":"oidc-jwt-canary"}`))
	})
	mux.HandleFunc("/api/proxy-token", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		minted = r.Header.Get("Authorization") + " " + string(b)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"token":"` + token + `","endpoint":"` + srv.URL + `/proxy"}`))
	})
	mux.HandleFunc("/proxy/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		proxyCalls++
		mu.Unlock()
		_, named := req["model"]
		if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("x-api-key") != "" || named {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		notes, _ := json.Marshal(map[string]string{"0": note})
		_ = json.NewEncoder(w).Encode(map[string]any{
			"content":     []map[string]string{{"type": "text", "text": string(notes)}},
			"stop_reason": "end_turn",
			"usage":       map[string]int{"input_tokens": 100, "output_tokens": 20},
		})
	})

	ws := fixture(t)
	bin := filepath.Join(t.TempDir(), "arkwarden-runbooks")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	githubEnv := filepath.Join(t.TempDir(), "github_env")
	env := []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "CI=true",
		"RUNNER_TEMP=" + t.TempDir(), "GITHUB_ENV=" + githubEnv, "GITHUB_WORKSPACE=" + ws,
		"CLOUD_URL=" + srv.URL, "ACTIONS_ID_TOKEN_REQUEST_URL=" + srv.URL + "/oidc?x=1",
		"ACTIONS_ID_TOKEN_REQUEST_TOKEN=runtime-token-canary",
		"BINARY=" + bin, "REPO=repo", "OUT=repo/docs/arkwarden", "INVENTORY=" + filepath.Join(ws, "inventory.json"),
		"GRAPH=" + filepath.Join(ws, "graph.json"), "RUNBOOKS=true", "CONTROLS=false", "PROSE=managed",
		"EXCLUDE=", "MAX_CALLS=", "MAX_TOKENS=",
	}
	var logs strings.Builder
	step := func(name string) {
		t.Helper()
		// GitHub hands what a step writes to GITHUB_ENV to the steps after it.
		exported, _ := os.ReadFile(githubEnv) //nolint:gosec // a temporary file
		cmd := exec.CommandContext(t.Context(), "bash", "-c", "set -eo pipefail\n"+stepShell(t, name))
		cmd.Dir = ws
		cmd.Env = append(append([]string{}, env...), strings.Fields(string(exported))...)
		out, err := cmd.CombinedOutput()
		logs.Write(out)
		if err != nil {
			t.Fatalf("step %q: %v\n%s", name, err, out)
		}
	}
	step("Get a managed proxy token")
	step("Generate the documents")
	step("Verify the documents against the code")

	mu.Lock()
	defer mu.Unlock()
	if !strings.HasPrefix(minted, "Bearer oidc-jwt-canary ") || !strings.Contains(minted, `"product":"runbooks"`) {
		t.Errorf("the mint request was %q", minted)
	}
	if proxyCalls == 0 {
		t.Fatalf("the managed proxy was never called:\n%s", logs.String())
	}
	var noted int
	for path, doc := range snapshot(t, filepath.Join(ws, "repo", "docs", "arkwarden")) {
		if strings.Contains(doc, note) {
			noted++
		}
		for _, secret := range []string{token, "oidc-jwt-canary", "runtime-token-canary"} {
			if strings.Contains(doc, secret) {
				t.Errorf("%s carries %q", path, secret)
			}
		}
	}
	if noted == 0 {
		t.Errorf("no document carries the model's note:\n%s", logs.String())
	}
	for _, secret := range []string{token, "oidc-jwt-canary", "runtime-token-canary"} {
		if strings.Contains(unmasked(logs.String()), secret) {
			t.Errorf("the log shows %q", secret)
		}
	}
	t.Logf("%d model calls, %d documents with the note", proxyCalls, noted)
}
