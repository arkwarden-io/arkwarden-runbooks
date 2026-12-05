// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/controls"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/render"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// genOptions are the flags of generate and estimate.
type genOptions struct {
	repo, inventory, graph, out, prose string
	runbooks, controls, yes            bool
}

func (o *genOptions) flags(fs *flag.FlagSet) {
	fs.StringVar(&o.repo, "repo", ".", "the Terraform repository to read")
	fs.StringVar(&o.inventory, "inventory", "", "an inventory/v1 file from Arkwarden Import")
	fs.StringVar(&o.graph, "graph", "", "a graph/v1 file from Arkwarden Import")
	fs.StringVar(&o.out, "out", "docs/arkwarden", "where the documents go; inside --repo")
	fs.BoolVar(&o.runbooks, "runbooks", false, "also write the runbooks")
	fs.BoolVar(&o.controls, "controls", false, "also write the control mapping, which links to the runbooks and so writes them too")
	fs.StringVar(&o.prose, "prose", "none", "where extra step text comes from: none, managed or key")
}

func (o *genOptions) validate() error {
	switch o.prose {
	case "none", "managed", "key":
	default:
		return usagef("--prose must be none, managed or key, not %q", o.prose)
	}
	return nil
}

// wantRunbooks reports whether runbooks are planned and written: the control
// mapping links to them.
func (o *genOptions) wantRunbooks() bool { return o.runbooks || o.controls }

// plan is the loaded estate and the runbooks of each environment.
type plan struct {
	est      *estate.Estate
	runbooks map[string][]runbook.Runbook // by environment name
}

func (o *genOptions) load(ctx context.Context, wantRunbooks bool) (*plan, error) {
	est, err := input.Load(input.Options{Repo: o.repo, Inventory: o.inventory, Graph: o.graph})
	if err != nil {
		return nil, err
	}
	est.Commit = gitCommit(ctx, o.repo)
	p := &plan{est: est, runbooks: map[string][]runbook.Runbook{}}
	for _, env := range est.Environments {
		if !validEnvName.MatchString(env.Name) {
			return nil, fmt.Errorf("the environment name %q cannot be used as a directory name", env.Name)
		}
		if wantRunbooks {
			p.runbooks[env.Name] = runbook.Plan(env)
		}
	}
	return p, nil
}

var validEnvName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

var commitRE = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// gitCommit is HEAD of the git repository holding repo, or "" when repo is not
// in one or git is not installed.
func gitCommit(ctx context.Context, repo string) string {
	out, err := exec.CommandContext(ctx, "git", "-C", repo, "rev-parse", "HEAD").Output() //nolint:gosec // repo is the user's own flag
	if err != nil {
		return ""
	}
	if s := strings.TrimSpace(string(out)); commitRE.MatchString(s) {
		return s
	}
	return ""
}

// llmRunbooks are all the plan's runbooks, in the order the documents are
// written, for the cost estimate.
func (p *plan) llmRunbooks() []llm.Runbook {
	var out []llm.Runbook
	for _, env := range p.est.Environments {
		for _, rb := range p.runbooks[env.Name] {
			out = append(out, toLLM(rb))
		}
	}
	return out
}

func (c *cli) estimate(ctx context.Context, args []string) error {
	var o genOptions
	fs := c.flagSet("estimate")
	o.flags(fs)
	if err := parse(fs, args); err != nil {
		return err
	}
	if err := o.validate(); err != nil {
		return err
	}
	if o.prose == "none" {
		fmt.Fprintln(c.stdout, "--prose none: the runbooks are written from their templates, with no model call and no cost")
		return nil
	}
	p, err := o.load(ctx, true)
	if err != nil {
		return err
	}
	fmt.Fprintln(c.stdout, llm.Estimate(p.llmRunbooks(), ""))
	return ctx.Err()
}

func (c *cli) generate(ctx context.Context, args []string) error {
	var o genOptions
	fs := c.flagSet("generate")
	o.flags(fs)
	fs.BoolVar(&o.yes, "yes", false, "make the prose calls without asking; CI=true does the same")
	if err := parse(fs, args); err != nil {
		return err
	}
	if err := o.validate(); err != nil {
		return err
	}
	if o.prose != "none" && !o.wantRunbooks() {
		return usagef("--prose %s needs --runbooks", o.prose)
	}
	l, err := newLayout(o.repo, o.out)
	if err != nil {
		return err
	}
	p, err := o.load(ctx, o.wantRunbooks())
	if err != nil {
		return err
	}
	prose, err := c.proseFor(o, p)
	if err != nil {
		return err
	}
	docs, err := renderAll(ctx, o, l, p, prose)
	if err != nil {
		return err
	}
	if problems := checkDocs(o.repo, l, p.est, docs); len(problems) > 0 {
		for _, line := range problems {
			fmt.Fprintln(c.stderr, line)
		}
		return fmt.Errorf("%d problem(s) in the generated documents; nothing was written", len(problems))
	}
	prev, err := readManifest(o.out)
	if err != nil {
		return err
	}
	if err := writeOutput(o.out, docs, newManifest(p.est.Commit, docs), prev); err != nil {
		return err
	}
	fmt.Fprintf(c.stdout, "wrote %d documents and %s to %s\n", len(docs), manifestName, o.out)
	return nil
}

// proseFor prints what the prose would cost and, once that is accepted, builds
// the backend. It returns nil for --prose none and when no runbook has steps.
func (c *cli) proseFor(o genOptions, p *plan) (runbook.Prose, error) {
	if o.prose == "none" {
		return nil, nil
	}
	cost := llm.Estimate(p.llmRunbooks(), "")
	if cost.Calls == 0 {
		return nil, nil
	}
	fmt.Fprintln(c.stdout, "prose estimate:", cost)
	if !o.yes && c.getenv("CI") != "true" {
		return nil, usagef("--prose %s would make %d call(s); add --yes to proceed", o.prose, cost.Calls)
	}
	backend, err := c.newProse(o.prose)
	if err != nil {
		return nil, err
	}
	return proseAdapter{backend}, nil
}

// layout says where the output directory sits in the repository: the documents
// link to the code with a path that depends on how deep that is.
type layout struct {
	rel    string // out relative to the repository, slash-separated; "" for the root
	prefix string // path from <out>/<env> back to the repository root
}

func newLayout(repo, out string) (layout, error) {
	absRepo, err := filepath.Abs(repo)
	if err != nil {
		return layout{}, err
	}
	absOut, err := filepath.Abs(out)
	if err != nil {
		return layout{}, err
	}
	rel, err := filepath.Rel(absRepo, absOut)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return layout{}, usagef("--out %s must be inside --repo %s so the documents can link to the code", out, repo)
	}
	rel = filepath.ToSlash(rel)
	if rel == "." {
		return layout{prefix: "../"}, nil
	}
	return layout{rel: rel, prefix: strings.Repeat("../", strings.Count(rel, "/")+2)}, nil
}

// repoPath is the path of a document relative to the repository.
func (l layout) repoPath(doc string) string { return path.Join(l.rel, doc) }

// codeLink is the prefix package render puts on links to the code, which
// assumes the default output directory two levels below the root.
const codeLink = "](../../../"

func (l layout) relink(doc []byte) []byte {
	if l.prefix == "../../../" {
		return doc
	}
	return bytes.ReplaceAll(doc, []byte(codeLink), []byte("]("+l.prefix))
}

// renderAll renders every document in memory, keyed by path under out.
func renderAll(ctx context.Context, o genOptions, l layout, p *plan, prose runbook.Prose) (map[string][]byte, error) {
	docs := map[string][]byte{}
	for _, env := range p.est.Environments {
		put := func(name string, fn func(w *bytes.Buffer) error) error {
			var b bytes.Buffer
			if err := fn(&b); err != nil {
				return fmt.Errorf("%s/%s: %w", env.Name, name, err)
			}
			docs[path.Join(env.Name, name)] = l.relink(b.Bytes())
			return nil
		}
		if err := put("architecture.md", func(w *bytes.Buffer) error { return render.Overview(w, p.est, env) }); err != nil {
			return nil, err
		}
		if err := put("catalogue.md", func(w *bytes.Buffer) error { return render.Catalogue(w, p.est, env) }); err != nil {
			return nil, err
		}
		if err := renderRunbooks(ctx, o, env, p.runbooks[env.Name], prose, put); err != nil {
			return nil, err
		}
	}
	return docs, nil
}

func renderRunbooks(ctx context.Context, o genOptions, env estate.Environment, rbs []runbook.Runbook,
	prose runbook.Prose, put func(string, func(*bytes.Buffer) error) error) error {
	if !o.wantRunbooks() {
		return nil
	}
	coverage := map[string][]string{}
	for _, rb := range rbs {
		coverage[rb.ID] = rb.Resources
		err := put(path.Join("runbooks", rb.ID+".md"), func(w *bytes.Buffer) error {
			return runbook.RenderContext(ctx, w, rb, prose)
		})
		if err != nil {
			return err
		}
	}
	if !o.controls {
		return nil
	}
	return put("controls.md", func(w *bytes.Buffer) error { return controls.RenderCoverage(w, env, coverage) })
}

// envOf is the environment a document belongs to: its first path element.
func envOf(doc string) string { return strings.SplitN(doc, "/", 2)[0] }
