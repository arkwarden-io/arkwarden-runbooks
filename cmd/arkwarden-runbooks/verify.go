// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/verify"
)

// verify re-reads the documents under --out, checks them against the
// manifest and runs the same checks generate runs.
func (c *cli) verify(args []string) error {
	var repo, out, inventory, graph string
	fs := c.flagSet("verify")
	fs.StringVar(&repo, "repo", ".", "the Terraform repository the documents describe")
	fs.StringVar(&out, "out", "docs/arkwarden", "where the documents are; inside --repo")
	fs.StringVar(&inventory, "inventory", "", "the inventory/v1 file generate was given, if any")
	fs.StringVar(&graph, "graph", "", "the graph/v1 file generate was given, if any")
	if err := parse(fs, args); err != nil {
		return err
	}
	l, err := newLayout(repo, out)
	if err != nil {
		return err
	}
	m, err := readManifest(out)
	if err != nil {
		return err
	}
	if m == nil {
		return fmt.Errorf("no %s in %s; run generate first", manifestName, out)
	}
	docs, lines := readListed(out, m)
	est, err := input.Load(input.Options{Repo: repo, Inventory: inventory, Graph: graph})
	if err != nil {
		return err
	}
	lines = append(lines, checkDocs(repo, l, est, docs)...)
	if len(lines) > 0 {
		for _, line := range lines {
			fmt.Fprintln(c.stderr, line)
		}
		return fmt.Errorf("%d problem(s) in the documents under %s", len(lines), out)
	}
	fmt.Fprintf(c.stdout, "%d documents under %s check out\n", len(m.Files), out)
	return nil
}

// readListed reads the files the manifest lists and reports the ones that are
// missing or whose hash differs.
func readListed(out string, m *manifest) (map[string][]byte, []string) {
	docs := map[string][]byte{}
	var lines []string
	for _, f := range m.Files {
		body, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(f.Path))) //nolint:gosec // listed in the manifest, validated as a path under out
		if err != nil {
			lines = append(lines, fmt.Sprintf("%s: listed in %s but cannot be read", f.Path, manifestName))
			continue
		}
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != f.SHA256 {
			lines = append(lines, fmt.Sprintf("%s: differs from %s; edited by hand or out of date, run generate", f.Path, manifestName))
		}
		docs[f.Path] = body
	}
	return docs, lines
}

// checkDocs is checkAll for documents read back from disk. Their environment
// is the directory name; when the estate loaded here has no environment of
// that name (generate was given a graph that verify was not), the documents
// are checked against the union of every environment's addresses.
func checkDocs(repo string, l layout, est *estate.Estate, docs map[string][]byte) []string {
	byDir := map[string]map[string][]byte{}
	for name := range docs {
		dir := envOf(name)
		if byDir[dir] == nil {
			byDir[dir] = map[string][]byte{}
		}
		if strings.HasSuffix(name, ".md") {
			byDir[dir][l.repoPath(name)] = docs[name]
		}
	}
	var lines []string
	for _, e := range sortedKeys(byDir) {
		for _, pr := range verify.Check(repo, envNamed(est, e), byDir[e]) {
			lines = append(lines, pr.String())
		}
	}
	return lines
}

func envNamed(est *estate.Estate, name string) estate.Environment {
	all := estate.Environment{Name: name}
	for _, e := range est.Environments {
		if e.Name == name {
			return e
		}
		all.Resources = append(all.Resources, e.Resources...)
		all.Modules = append(all.Modules, e.Modules...)
	}
	return all
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
