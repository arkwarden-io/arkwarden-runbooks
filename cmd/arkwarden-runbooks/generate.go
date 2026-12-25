// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/controls"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/render"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/verify"
)

// genOptions are the flags of generate and estimate.
type genOptions struct {
	repo, inventory, graph, out, prose string
	runbooks, controls, yes            bool
	maxCalls, maxTokens                int
	exclude                            stringList
}

// stringList is a flag that may be given more than once.
type stringList []string

func (l *stringList) String() string { return strings.Join(*l, ",") }

func (l *stringList) Set(v string) error {
	*l = append(*l, v)
	return nil
}

func (o *genOptions) flags(fs *flag.FlagSet) {
	fs.StringVar(&o.repo, "repo", ".", "the Terraform repository to read")
	fs.StringVar(&o.inventory, "inventory", "", "an inventory/v1 file from ArkWarden Import")
	fs.StringVar(&o.graph, "graph", "", "a graph/v1 file from ArkWarden Import")
	fs.StringVar(&o.out, "out", "docs/arkwarden", "where the documents go; inside --repo")
	fs.Var(&o.exclude, "exclude", "a path or glob, relative to --repo, whose Terraform is not read; repeat for more (verify needs the same ones)")
	fs.BoolVar(&o.runbooks, "runbooks", false, "also write the runbooks")
	fs.BoolVar(&o.controls, "controls", false, "also write the control mapping, which links to the runbooks and so writes them too")
	fs.StringVar(&o.prose, "prose", "none", "where extra step text comes from: none, managed or key")
	fs.IntVar(&o.maxCalls, "max-calls", llm.DefaultMaxCalls, "the most model calls a run may make, retries included; a larger estimate is refused, even with --yes or CI=true")
	fs.IntVar(&o.maxTokens, "max-tokens", llm.DefaultMaxTokens, "the most input plus output tokens a run may use; a larger estimate is refused, even with --yes or CI=true")
}

func (o *genOptions) validate() error {
	switch o.prose {
	case "none", "managed", "key":
	default:
		return usagef("--prose must be none, managed or key, not %q", o.prose)
	}
	if o.maxCalls < 1 || o.maxTokens < 1 {
		return usagef("--max-calls and --max-tokens must be at least 1")
	}
	return nil
}

// wantRunbooks reports whether runbooks are planned and written: the control
// mapping links to them.
func (o *genOptions) wantRunbooks() bool { return o.runbooks || o.controls }

// plan is the loaded estate and the runbooks of each environment.
type plan struct {
	est      *estate.Estate
	runbooks map[string][]runbook.Runbook // by environment name; empty when none are written
	// procedures is every environment's plan, written or not.
	procedures map[string][]runbook.Runbook
	handbook   *input.Handbook
	facts      *facts.File // nil without one
}

func (o *genOptions) load(wantRunbooks bool) (*plan, error) {
	est, err := input.Load(input.Options{Repo: o.repo, Inventory: o.inventory, Graph: o.graph, Exclude: o.exclude})
	if err != nil {
		return nil, err
	}
	var roots []string
	for _, env := range est.Environments {
		roots = append(roots, env.Roots...)
	}
	hb, err := input.ReadHandbook(input.Options{Repo: o.repo, Exclude: o.exclude}, roots)
	if err != nil {
		return nil, err
	}
	f, err := attachFacts(o.repo, est)
	if err != nil {
		return nil, err
	}
	p := &plan{est: est, facts: f, handbook: hb, runbooks: map[string][]runbook.Runbook{}, procedures: map[string][]runbook.Runbook{}}
	for _, env := range est.Environments {
		if !validEnvName.MatchString(env.Name) {
			return nil, fmt.Errorf("the environment name %q cannot be used as a directory name", env.Name)
		}
		p.procedures[env.Name] = runbook.Plan(env)
		if wantRunbooks {
			p.runbooks[env.Name] = p.procedures[env.Name]
		}
	}
	return p, nil
}

var validEnvName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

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

// overCeiling reports whether the estimated prose is more than the run may
// spend.
func (o *genOptions) overCeiling(cost llm.Cost) bool {
	return cost.Calls > o.maxCalls || cost.InputTokens+cost.OutputTokens > o.maxTokens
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
	p, err := o.load(true)
	if err != nil {
		return err
	}
	cost := llm.Estimate(p.llmRunbooks(), "")
	fmt.Fprintln(c.stdout, cost)
	if o.overCeiling(cost) {
		fmt.Fprintf(c.stdout, "over the ceiling of %d call(s) and %d tokens: generate would refuse; raise --max-calls or --max-tokens\n", o.maxCalls, o.maxTokens)
	}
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
	o.out = inRepo(o.repo, o.out)
	l, err := newLayout(o.repo, o.out)
	if err != nil {
		return err
	}
	p, err := o.load(o.wantRunbooks())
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
	problems := checkDocs(o.repo, l, p.est, docs)
	for _, pr := range verify.Facts(p.est, p.facts, render.MaintenanceTasks) {
		problems = append(problems, pr.String())
	}
	if len(problems) > 0 {
		for _, line := range problems {
			fmt.Fprintln(c.stderr, line)
		}
		return fmt.Errorf("%d problem(s) in the generated documents; nothing was written", len(problems))
	}
	root, err := openOutput(o.out, true)
	if err != nil {
		return err
	}
	defer root.Close()
	prev, err := readManifest(root)
	if err != nil {
		return err
	}
	kept, err := writeOutput(root, docs, newManifest(docs), prev)
	if err != nil {
		return err
	}
	for _, p := range kept {
		fmt.Fprintf(c.stderr, "%s: no longer generated, but left in place because it differs from %s or cannot be read\n", p, manifestName)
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
	if o.overCeiling(cost) {
		return nil, fmt.Errorf("--prose %s would exceed the ceiling of %d call(s) and %d tokens; "+
			"raise --max-calls or --max-tokens, or use --prose none", o.prose, o.maxCalls, o.maxTokens)
	}
	if !o.yes && c.getenv("CI") != "true" {
		return nil, usagef("--prose %s would make %d call(s); add --yes to proceed", o.prose, cost.Calls)
	}
	backend, err := c.newProse(o.prose, proseLimits{calls: o.maxCalls, tokens: o.maxTokens})
	if err != nil {
		return nil, err
	}
	return &proseAdapter{backend: backend, warn: c.stderr}, nil
}

// layout says where the output directory sits in the repository: the documents
// link to the code with a path that depends on how deep that is.
type layout struct {
	rel    string // out relative to the repository, slash-separated; "" for the root
	prefix string // path from <out>/<env> back to the repository root
}

// inRepo resolves --out: a relative one is a path inside --repo, wherever the
// command runs from, as the usage says; an absolute one is taken as it is.
func inRepo(repo, out string) string {
	if filepath.IsAbs(out) {
		return out
	}
	return filepath.Join(repo, out)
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
	if rel == "." {
		return layout{}, usagef("--out %s is the repository itself; give a directory of its own below --repo, such as docs/arkwarden", out)
	}
	if err := refuseSymlinks(absRepo, rel); err != nil {
		return layout{}, err
	}
	rel = filepath.ToSlash(rel)
	return layout{rel: rel, prefix: strings.Repeat("../", strings.Count(rel, "/")+2)}, nil
}

// refuseSymlinks fails when --out, or a directory on the way to it from the
// repository, is a symbolic link: the documents would be written to wherever it
// points, which may be outside the repository. A part that does not exist yet is
// made as a plain directory.
func refuseSymlinks(absRepo, rel string) error {
	cur := absRepo
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			return usagef("--out %s goes through the symbolic link %s; give the real directory", rel, cur)
		}
	}
	return nil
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
		if err := renderHandbook(o, env, p, put); err != nil {
			return nil, err
		}
		if err := renderRunbooks(ctx, o, env, p.runbooks[env.Name], prose, put); err != nil {
			return nil, err
		}
		index, err := indexDoc(env, docs, p.runbooks[env.Name], p.procedures[env.Name])
		if err != nil {
			return nil, err
		}
		docs[path.Join(env.Name, "index.md")] = index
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

// renderHandbook writes the handbook pages that have something to say. They
// name the procedures of the environment whether or not the runbooks are
// written, and link them only when they are.
func renderHandbook(o genOptions, env estate.Environment, p *plan, put func(string, func(*bytes.Buffer) error) error) error {
	opts := render.HandbookOptions{Runbooks: p.procedures[env.Name], Written: o.wantRunbooks()}
	if env.Facts != nil {
		opts.Intervals = env.Facts.Maintenance
	}
	pages := render.Handbook(env, p.handbook, opts)
	for _, name := range sortedKeys(pages) {
		if err := put(name, func(w *bytes.Buffer) error { _, err := w.Write(pages[name]); return err }); err != nil {
			return err
		}
	}
	return nil
}

// envOf is the environment a document belongs to: its first path element.
func envOf(doc string) string { return strings.SplitN(doc, "/", 2)[0] }
