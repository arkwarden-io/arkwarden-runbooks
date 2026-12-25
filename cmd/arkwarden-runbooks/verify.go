// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/render"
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
	var exclude stringList
	fs.Var(&exclude, "exclude", "the --exclude paths generate was given, if any; repeat for more")
	if err := parse(fs, args); err != nil {
		return err
	}
	out = inRepo(repo, out)
	l, err := newLayout(repo, out)
	if err != nil {
		return err
	}
	root, err := openOutput(out, false)
	if err != nil {
		return err
	}
	if root != nil {
		defer root.Close()
	}
	m, err := readManifest(root)
	if err != nil {
		return err
	}
	if m == nil {
		return fmt.Errorf("no %s in %s; run generate first", manifestName, out)
	}
	docs, lines := readListed(root, m)
	est, err := input.Load(input.Options{Repo: repo, Inventory: inventory, Graph: graph, Exclude: exclude})
	if err != nil {
		return err
	}
	lines = append(lines, checkDocs(repo, l, est, docs)...)
	team, err := attachFacts(repo, est)
	if err != nil {
		return err
	}
	for _, pr := range verify.Facts(est, team, render.MaintenanceTasks) {
		lines = append(lines, pr.String())
	}
	for _, n := range reviewNotes(team, c.now()) {
		fmt.Fprintln(c.stdout, n)
	}
	if len(lines) > 0 {
		for _, line := range lines {
			fmt.Fprintln(c.stderr, line)
		}
		return fmt.Errorf("%d problem(s) in the documents under %s", len(lines), out)
	}
	fmt.Fprintf(c.stdout, "%d documents under %s check out\n", len(docs), out)
	for _, n := range verifyNotes(inventory, graph) {
		fmt.Fprintln(c.stdout, n)
	}
	return nil
}

// verifyNotes says what a passing verify did not check: it finds what a
// document names that is not in the code, not what a document leaves out, and
// it reads only the Import files it was given.
func verifyNotes(inventory, graph string) []string {
	notes := []string{"note: verify checks that what the documents name exists; it does not find a resource the documents leave out. Run generate and look at what changes."}
	switch {
	case inventory == "" && graph == "":
		notes = append(notes, "note: no --inventory and no --graph given, so only the Terraform was read. If generate was given them, give verify the same files.")
	case inventory == "":
		notes = append(notes, "note: no --inventory given, so the inventory's accounts and regions were not read. If generate was given it, give verify the same file.")
	case graph == "":
		notes = append(notes, "note: no --graph given, so the graph's environments and dependencies were not read. If generate was given it, give verify the same file.")
	}
	return notes
}

// readListed reads the files the manifest lists and reports the ones that are
// missing or whose hash differs. It then reads every other Markdown file under
// the output directory, which it reports as not listed: manifest.json lives in
// the repository, so a pull request can edit it, and a document it leaves out
// must not skip the checks.
func readListed(root *os.Root, m *manifest) (map[string][]byte, []string) {
	docs := map[string][]byte{}
	var lines []string
	listed := map[string]bool{}
	for _, f := range m.Files {
		listed[f.Path] = true
		body, err := root.ReadFile(f.Path)
		if err != nil {
			lines = append(lines, fmt.Sprintf("%s: listed in %s but cannot be read", f.Path, manifestName))
			continue
		}
		if hashOf(body) != f.SHA256 {
			lines = append(lines, fmt.Sprintf("%s: differs from %s; edited by hand or out of date, run generate", f.Path, manifestName))
		}
		docs[f.Path] = body
	}
	err := fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			lines = append(lines, fmt.Sprintf("%s: cannot be read", p))
			return nil //nolint:nilerr // reported as a problem; the walk goes on to the other files
		}
		if d.IsDir() || !isMarkdown(p) || listed[p] {
			return nil
		}
		lines = append(lines, fmt.Sprintf("%s: not listed in %s; generate did not write it, so remove it or run generate", p, manifestName))
		if body, err := root.ReadFile(p); err == nil {
			docs[p] = body // checked all the same
		}
		return nil
	})
	if err != nil {
		lines = append(lines, fmt.Sprintf("the output directory cannot be walked: %v", err))
	}
	return docs, lines
}

// isMarkdown reports whether a file is a document the checks read.
func isMarkdown(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".md", ".markdown":
		return true
	}
	return false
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
		if isMarkdown(name) {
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
