// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// RUN-03, RUN-05, RUN-12, RUN-20 (the Action half): the "Get a managed proxy
// token" step of action.yml is run as written, in bash, against a fake GitHub
// OIDC endpoint and a fake Cloud.

// tokenStep returns the shell of the step named "Get a managed proxy token".
func tokenStep(t *testing.T) string { return stepShell(t, "Get a managed proxy token") }

// stepShell returns the shell of the action.yml step with the given name.
func stepShell(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../action.yml")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	var out []string
	in, inRun := false, false
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, "    - name: "):
			inRun = false
			in = strings.Contains(l, name)
		case in && strings.HasPrefix(l, "      run: |"):
			inRun = true
		case in && inRun:
			out = append(out, strings.TrimPrefix(l, "        "))
		}
	}
	if len(out) < 5 {
		t.Fatalf("the step %q was not found in action.yml (%d lines)", name, len(out))
	}
	return strings.Join(out, "\n")
}

type stepRun struct {
	exit       int
	out        string
	githubEnv  string
	oidcCalls  int32
	cloudCalls int32
	cloudBody  string
}

// runTokenStep runs the step. status and body are what the fake Cloud answers.
func runTokenStep(t *testing.T, cloudURL func(fake string) string, status int, body string, withOIDC bool, preset map[string]string) stepRun {
	t.Helper()
	var r stepRun
	oidc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&r.oidcCalls, 1)
		_, _ = w.Write([]byte(`{"value":"oidc-jwt-canary"}`))
	}))
	defer oidc.Close()
	cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&r.cloudCalls, 1)
		b, _ := io.ReadAll(req.Body)
		r.cloudBody = string(b)
		if req.Header.Get("Authorization") != "Bearer oidc-jwt-canary" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer cloud.Close()

	dir := t.TempDir()
	script := filepath.Join(dir, "step.sh")
	if err := os.WriteFile(script, []byte(tokenStep(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	r.githubEnv = filepath.Join(dir, "github_env")
	env := []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + dir,
		"CLOUD_URL=" + cloudURL(cloud.URL), "RUNNER_TEMP=" + dir, "GITHUB_ENV=" + r.githubEnv,
	}
	if withOIDC {
		env = append(env, "ACTIONS_ID_TOKEN_REQUEST_URL="+oidc.URL+"/token?x=1", "ACTIONS_ID_TOKEN_REQUEST_TOKEN=runtime-token-canary")
	}
	for k, v := range preset {
		env = append(env, k+"="+v)
	}
	cmd := exec.CommandContext(t.Context(), "bash", script)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	r.out = string(out)
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		r.exit = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return r
}

func asIs(s string) func(string) string { return func(string) string { return s } }

func TestRUN20ForeignCloudURLsAreRefusedBeforeAnyTokenLeaves(t *testing.T) {
	for _, u := range []string{
		"https://arkwarden.io.evil.com", "https://evil.com/arkwarden.io", "https://evil.com?x=arkwarden.io",
		"http://arkwarden.io", "http://localhost.evil.com", "https://user@arkwarden.io", "https://arkwarden.io@evil.com",
		"ftp://arkwarden.io", "https://arkwarden.io:443@evil.com", "https://evilarkwarden.io", "", "file:///etc/passwd",
		"https://arkwarden.io/a b", "https://arkwarden.io/$(id)",
	} {
		r := runTokenStep(t, asIs(u), 200, `{}`, true, nil)
		if r.exit == 0 {
			t.Errorf("cloud-url %q was accepted:\n%s", u, r.out)
		}
		if r.oidcCalls != 0 || r.cloudCalls != 0 {
			t.Errorf("cloud-url %q: a request left the runner (oidc %d, cloud %d)", u, r.oidcCalls, r.cloudCalls)
		}
		if !strings.Contains(r.out, "cloud-url:") {
			t.Errorf("cloud-url %q: not the documented message:\n%s", u, r.out)
		}
	}
}

func TestRUN20MissingIDTokenPermissionIsNamed(t *testing.T) {
	r := runTokenStep(t, func(s string) string { return s }, 200, `{}`, false, nil)
	if r.exit == 0 || !strings.Contains(r.out, "id-token: write") {
		t.Fatalf("exit %d:\n%s", r.exit, r.out)
	}
	if r.cloudCalls != 0 {
		t.Error("a request left the runner without an OIDC token")
	}
}

func TestRUN03FreeTeamRefusalPrintsTheUpgradeHint(t *testing.T) {
	r := runTokenStep(t, func(s string) string { return s }, 403, `{"error":"runbooks_requires_team"}`, true, nil)
	if r.exit == 0 || !strings.Contains(r.out, "managed prose needs the ArkWarden Team plan or above; set prose: none or key") {
		t.Fatalf("exit %d:\n%s", r.exit, r.out)
	}
	if !strings.Contains(r.cloudBody, `"product":"runbooks"`) {
		t.Errorf("the mint did not ask for product runbooks: %q", r.cloudBody)
	}
}

func TestRUN05SpentBudgetFailsCleanlyWithStatusAndCodeOnly(t *testing.T) {
	r := runTokenStep(t, func(s string) string { return s }, 402, `{"error":"budget_spent","detail":"secret-detail-canary"}`, true, nil)
	if r.exit == 0 || !strings.Contains(r.out, "HTTP 402, error budget_spent") {
		t.Fatalf("exit %d:\n%s", r.exit, r.out)
	}
	for _, leak := range []string{"secret-detail-canary", "oidc-jwt-canary", "runtime-token-canary"} {
		if strings.Contains(unmasked(r.out), leak) {
			t.Errorf("the log shows %q:\n%s", leak, r.out)
		}
	}
	// a hostile error code must not reach the log verbatim
	r = runTokenStep(t, func(s string) string { return s }, 402, `{"error":"x\n::set-output name=pwn::1"}`, true, nil)
	if strings.Contains(r.out, "::set-output") || !strings.Contains(r.out, "error unknown") {
		t.Errorf("a hostile error code was printed:\n%s", r.out)
	}
}

func TestRUN04MintedTokenIsMaskedAndExportedNotPrinted(t *testing.T) {
	r := runTokenStep(t, func(s string) string { return s }, 200, `{"token":"tmpx_minted-canary.123","endpoint":"http://127.0.0.1:9/proxy"}`, true, nil)
	if r.exit != 0 {
		t.Fatalf("exit %d:\n%s", r.exit, r.out)
	}
	env, _ := os.ReadFile(r.githubEnv)
	if !strings.Contains(string(env), "ARKWARDEN_PROXY_TOKEN=tmpx_minted-canary.123") || !strings.Contains(string(env), "ARKWARDEN_PROXY_URL=http://127.0.0.1:9/proxy") {
		t.Errorf("GITHUB_ENV:\n%s", env)
	}
	if !strings.Contains(r.out, "::add-mask::tmpx_minted-canary.123") {
		t.Errorf("the token was not masked:\n%s", r.out)
	}
	if strings.Contains(unmasked(r.out), "tmpx_minted-canary.123") { // only inside add-mask
		t.Errorf("the token is printed outside the mask command:\n%s", r.out)
	}
	if strings.Contains(unmasked(r.out), "oidc-jwt-canary") {
		t.Errorf("the OIDC token is printed:\n%s", r.out)
	}
}

func TestRUN20AnEndpointThatIsNotHTTPSIsRefused(t *testing.T) {
	for _, ep := range []string{"http://evil.example/p", "javascript:alert(1)", "https://x/\n::error::y"} {
		body := `{"token":"tmpx_a","endpoint":` + jsonString(ep) + `}`
		r := runTokenStep(t, func(s string) string { return s }, 200, body, true, nil)
		if r.exit == 0 {
			t.Errorf("endpoint %q accepted", ep)
		}
	}
}

func TestRUN20ATokenAlreadyInTheEnvironmentSkipsTheExchange(t *testing.T) {
	r := runTokenStep(t, func(s string) string { return s }, 200, `{}`, true, map[string]string{"ARKWARDEN_PROXY_TOKEN": "tmpx_preset"})
	if r.exit != 0 || r.oidcCalls != 0 || r.cloudCalls != 0 {
		t.Fatalf("exit %d, oidc %d, cloud %d:\n%s", r.exit, r.oidcCalls, r.cloudCalls, r.out)
	}
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		switch c {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(c)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// unmasked is the log without its ::add-mask:: lines, which must name a secret
// for the runner to hide it.
func unmasked(log string) string {
	var keep []string
	for _, l := range strings.Split(log, "\n") {
		if !strings.HasPrefix(l, "::add-mask::") {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "\n")
}
