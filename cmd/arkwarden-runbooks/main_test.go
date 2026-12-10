// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
)

var update = flag.Bool("update", false, "rewrite the golden files")

const inputTestdata = "../../internal/input/testdata"

// fixture copies internal/input's testdata (the repository, its graph and its
// inventory) into a temporary directory and returns it.
func fixture(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(inputTestdata, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(inputTestdata, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

type result struct {
	code           int
	stdout, stderr string
}

func runCLI(t *testing.T, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	c := newCLI(&out, &errb, func(string) string { return "" })
	code := c.run(t.Context(), args)
	return result{code, out.String(), errb.String()}
}

func generateArgs(dir string, extra ...string) []string {
	return append([]string{
		"generate", "--repo", filepath.Join(dir, "repo"),
		"--graph", filepath.Join(dir, "graph.json"), "--inventory", filepath.Join(dir, "inventory.json"),
		"--out", filepath.Join(dir, "repo", "docs", "arkwarden"),
	}, extra...)
}

// snapshot reads every file under dir, keyed by slash path.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestGenerateEndToEnd(t *testing.T) {
	dir := fixture(t)
	out := filepath.Join(dir, "repo", "docs", "arkwarden")
	args := generateArgs(dir, "--runbooks", "--controls", "--prose", "none")

	if r := runCLI(t, args...); r.code != 0 {
		t.Fatalf("generate exited %d: %s", r.code, r.stderr)
	}
	first := snapshot(t, out)
	if r := runCLI(t, args...); r.code != 0 {
		t.Fatalf("second generate exited %d: %s", r.code, r.stderr)
	}
	second := snapshot(t, out)
	if len(first) != len(second) {
		t.Fatalf("file sets differ: %d and %d files", len(first), len(second))
	}
	for name, body := range first {
		if second[name] != body {
			t.Errorf("%s differs between two runs", name)
		}
	}

	verifyArgs := []string{"verify", "--repo", filepath.Join(dir, "repo"), "--out", out, "--graph", filepath.Join(dir, "graph.json"), "--inventory", filepath.Join(dir, "inventory.json")}
	if r := runCLI(t, verifyArgs...); r.code != 0 {
		t.Fatalf("verify exited %d: %s", r.code, r.stderr)
	}
	// Without the graph and inventory the documents name regions the estate does not have.
	if r := runCLI(t, "verify", "--repo", filepath.Join(dir, "repo"), "--out", out); r.code == 0 || !strings.Contains(r.stderr, "is not one of environment") {
		t.Errorf("verify without the graph exited %d: %s", r.code, r.stderr)
	}

	var m manifest
	if err := json.Unmarshal([]byte(first[manifestName]), &m); err != nil {
		t.Fatal(err)
	}
	var list strings.Builder
	for _, f := range m.Files {
		list.WriteString(f.Path + "\n")
		if len(f.SHA256) != 64 {
			t.Errorf("%s: sha256 %q", f.Path, f.SHA256)
		}
	}
	golden := filepath.Join("testdata", "manifest-files.golden")
	if *update {
		if err := os.WriteFile(golden, []byte(list.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden) //nolint:gosec // fixed path
	if err != nil {
		t.Fatalf("%v (run make golden)", err)
	}
	if list.String() != string(want) {
		t.Errorf("manifest files differ from %s (run make golden and review the diff)\n--- got ---\n%s", golden, list.String())
	}
}

func TestFreeDocumentsOnlyByDefault(t *testing.T) {
	dir := fixture(t)
	out := filepath.Join(dir, "repo", "docs", "arkwarden")
	if r := runCLI(t, generateArgs(dir)...); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	for name := range snapshot(t, out) {
		if strings.Contains(name, "runbooks/") || strings.HasSuffix(name, "controls.md") {
			t.Errorf("wrote %s without --runbooks or --controls", name)
		}
	}
}

func TestStaleFilesOfThePreviousManifestAreRemoved(t *testing.T) {
	dir := fixture(t)
	out := filepath.Join(dir, "repo", "docs", "arkwarden")
	if r := runCLI(t, generateArgs(dir, "--runbooks", "--controls")...); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	mine := filepath.Join(out, "notes.md")
	if err := os.WriteFile(mine, []byte("kept\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := runCLI(t, generateArgs(dir)...); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	got := snapshot(t, out)
	for name := range got {
		if strings.Contains(name, "runbooks") || strings.HasSuffix(name, "controls.md") {
			t.Errorf("%s is stale and was not removed", name)
		}
	}
	if got["notes.md"] != "kept\n" {
		t.Error("a file the manifest does not list was touched")
	}
	if _, err := os.Stat(filepath.Join(out, "development", "runbooks")); err == nil {
		t.Error("an empty runbooks directory was left behind")
	}
}

func TestVerifyFailsOnEditedAndBrokenDocuments(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	out := filepath.Join(repo, "docs", "arkwarden")
	if r := runCLI(t, generateArgs(dir, "--runbooks")...); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	doc := filepath.Join(out, "development", "catalogue.md")
	b, _ := os.ReadFile(doc) //nolint:gosec // a temporary file
	b = append(b, "\nSee `aws_s3_bucket.nowhere`.\n"...)
	if err := os.WriteFile(doc, b, 0o600); err != nil {
		t.Fatal(err)
	}
	r := runCLI(t, "verify", "--repo", repo, "--out", out)
	if r.code != 1 {
		t.Fatalf("verify exited %d, want 1: %s", r.code, r.stderr)
	}
	for _, want := range []string{"differs from manifest.json", "aws_s3_bucket.nowhere"} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.stderr)
		}
	}
}

func TestVerifyNeedsAManifest(t *testing.T) {
	dir := fixture(t)
	r := runCLI(t, "verify", "--repo", filepath.Join(dir, "repo"), "--out", filepath.Join(dir, "repo", "none"))
	if r.code != 1 || !strings.Contains(r.stderr, "run generate first") {
		t.Errorf("exit %d: %s", r.code, r.stderr)
	}
}

func TestOutDirectoryOfAnotherDepthStillLinksToTheCode(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	out := filepath.Join(repo, "arkwarden")
	args := append(generateArgs(dir), "--out", out)
	if r := runCLI(t, args...); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	b, _ := os.ReadFile(filepath.Join(out, "development", "catalogue.md")) //nolint:gosec // a temporary file
	if !strings.Contains(string(b), "](../../envs/dev/main.tf") || strings.Contains(string(b), "](../../../") {
		t.Errorf("links were not rewritten for the shallower output directory:\n%s", b)
	}
	if r := runCLI(t, "verify", "--repo", repo, "--out", out); r.code != 0 {
		t.Errorf("verify exited %d: %s", r.code, r.stderr)
	}
	if r := runCLI(t, append(generateArgs(dir), "--out", filepath.Join(dir, "elsewhere"))...); r.code != 2 {
		t.Errorf("an --out outside --repo exited %d, want 2", r.code)
	}
}

// A relative --out is inside --repo, whichever directory the command runs from.
func TestRelativeOutIsInsideTheRepository(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	t.Chdir(t.TempDir())
	inputs := []string{"--graph", filepath.Join(dir, "graph.json"), "--inventory", filepath.Join(dir, "inventory.json")}
	for _, tc := range []struct {
		name string
		out  []string // the --out flag, if any
		want string   // where the manifest should be, inside repo
	}{
		{"default", nil, "docs/arkwarden"},
		{"relative", []string{"--out", "runbooks"}, "runbooks"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string{"generate", "--repo", repo}, inputs...), tc.out...)
			if r := runCLI(t, args...); r.code != 0 {
				t.Fatalf("generate exited %d: %s", r.code, r.stderr)
			}
			if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(tc.want), manifestName)); err != nil {
				t.Fatalf("no manifest under %s in the repository: %v", tc.want, err)
			}
			if r := runCLI(t, append(append([]string{"verify", "--repo", repo}, inputs...), tc.out...)...); r.code != 0 {
				t.Errorf("verify exited %d: %s", r.code, r.stderr)
			}
		})
	}
	if r := runCLI(t, append(append([]string{"generate", "--repo", repo}, inputs...), "--out", "../elsewhere")...); r.code != 2 {
		t.Errorf("a relative --out that leaves --repo exited %d, want 2", r.code)
	}
}

func TestManifestDoesNotChangeWhenOnlyTheCommitDoes(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...) //nolint:gosec // fixed test arguments
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("commit", "-q", "-m", "one")
	manifestPath := filepath.Join(repo, "docs", "arkwarden", manifestName)
	if r := runCLI(t, generateArgs(dir)...); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	before, _ := os.ReadFile(manifestPath) //nolint:gosec // a temporary file
	git("commit", "-q", "--allow-empty", "-m", "two")
	if r := runCLI(t, generateArgs(dir)...); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	after, _ := os.ReadFile(manifestPath) //nolint:gosec // a temporary file
	if string(before) != string(after) {
		t.Errorf("manifest.json changed with the commit alone:\n%s\n---\n%s", before, after)
	}
	if strings.Contains(string(after), "commit") {
		t.Errorf("manifest.json names a commit:\n%s", after)
	}
}

// fakeProse is a model backend that notes only the first step.
type fakeProse struct{ calls int }

func (f *fakeProse) Expand(_ context.Context, rb llm.Runbook) (map[int]string, error) {
	f.calls++
	return map[int]string{0: "Fake note for " + rb.ID + "."}, nil
}

func TestProseNeedsConsentAfterTheEstimate(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	out := filepath.Join(repo, "docs", "arkwarden")
	fake := &fakeProse{}
	var stdout, stderr bytes.Buffer
	run := func(env map[string]string, extra ...string) int {
		stdout.Reset()
		stderr.Reset()
		c := newCLI(&stdout, &stderr, func(k string) string { return env[k] })
		c.newProse = func(string, proseLimits) (llm.Prose, error) { return fake, nil }
		return c.run(t.Context(), generateArgs(dir, append([]string{"--runbooks", "--prose", "key"}, extra...)...))
	}

	if code := run(nil); code != 2 || fake.calls != 0 {
		t.Fatalf("without --yes: exit %d, %d calls; stderr %s", code, fake.calls, stderr.String())
	}
	if !strings.Contains(stdout.String(), "prose estimate: 4 call(s)") || !strings.Contains(stderr.String(), "--yes") {
		t.Errorf("the estimate and the way to proceed were not printed:\n%s\n%s", stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("output was written before consent")
	}

	if code := run(map[string]string{"CI": "true"}); code != 0 || fake.calls != 4 {
		t.Fatalf("with CI=true: exit %d, %d calls; stderr %s", code, fake.calls, stderr.String())
	}
	b, _ := os.ReadFile(filepath.Join(out, "development", "runbooks", "db-restore.md")) //nolint:gosec // a temporary file
	if !strings.Contains(string(b), "Fake note for db-restore.") {
		t.Errorf("prose is not in the runbook:\n%s", b)
	}

	est := runCLI(t, "estimate", "--repo", repo, "--prose", "managed")
	if est.code != 0 || !strings.Contains(est.stdout, "4 call(s)") {
		t.Errorf("estimate: exit %d: %s%s", est.code, est.stdout, est.stderr)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		nil, {"bogus"}, {"generate", "--prose", "x"}, {"generate", "--nope"}, {"generate", "extra"},
		{"generate", "--prose", "key"},
	} {
		if r := runCLI(t, args...); r.code != 2 {
			t.Errorf("%v exited %d, want 2", args, r.code)
		}
	}
}

func TestVersion(t *testing.T) {
	if r := runCLI(t, "version"); r.code != 0 || r.stdout != "arkwarden-runbooks dev\n" {
		t.Errorf("exit %d, output %q", r.code, r.stdout)
	}
}

func TestExcludeReachesGenerateEstimateAndVerify(t *testing.T) {
	dir := fixture(t)
	repo := filepath.Join(dir, "repo")
	out := filepath.Join(repo, "docs", "arkwarden")
	base := generateArgs(dir, "--runbooks")

	if r := runCLI(t, base...); r.code != 0 {
		t.Fatalf("generate exited %d: %s", r.code, r.stderr)
	}
	all := snapshot(t, out)

	// A repeated flag: both are read; a second pattern changes nothing it does not match.
	excluded := append(append([]string{}, base...), "--exclude", "envs/dev", "--exclude", "nothing/here")
	if r := runCLI(t, excluded...); r.code != 0 {
		t.Fatalf("generate with --exclude exited %d: %s", r.code, r.stderr)
	}
	less := snapshot(t, out)
	same := true
	for name, body := range all {
		if less[name] != body {
			same = false
		}
	}
	if same && len(all) == len(less) {
		t.Fatal("--exclude envs/dev changed no document")
	}

	verify := []string{"verify", "--repo", repo, "--out", out, "--graph", filepath.Join(dir, "graph.json"), "--inventory", filepath.Join(dir, "inventory.json")}
	if r := runCLI(t, append(append([]string{}, verify...), "--exclude", "envs/dev", "--exclude", "nothing/here")...); r.code != 0 {
		t.Errorf("verify with the same --exclude exited %d: %s", r.code, r.stderr)
	}
	if r := runCLI(t, verify...); r.code == 0 {
		t.Error("verify without the --exclude generate was given passed")
	}
	if r := runCLI(t, "generate", "--repo", repo, "--out", out, "--exclude", "["); r.code == 0 || !strings.Contains(r.stderr, "exclude pattern") {
		t.Errorf("a malformed --exclude exited %d: %s", r.code, r.stderr)
	}
}
