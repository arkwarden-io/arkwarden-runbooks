// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

// Pipeline files are untrusted input. They are size limited and decoded into a
// node tree, which does not expand aliases; the walk of the tree counts every
// node it visits, aliases followed, so a file built to expand without end
// stops at the limit. Only names are kept: never a value.

package input

import (
	"bytes"
	"errors"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Pipeline is one CI/CD definition. Every string in it comes from the file:
// write it as text, not as Markdown.
type Pipeline struct {
	File, System, Name string
	Triggers           []string
	Environments       []string
	Secrets            []string // names only
	Groups             []string // Azure variable groups
	InheritsSecrets    bool     // a job passes all the caller's secrets on
	Includes           bool     // it includes files that are not read
	Unread             string   // why the file was not read; the rest is empty
}

const (
	maxPipelineBytes = 512 << 10
	maxPipelineFiles = 100
	maxYAMLNodes     = 50000
	maxYAMLDepth     = 64
)

func (h *reader) pipelines() []Pipeline {
	var out []Pipeline
	add := func(rel, system string) {
		ext := path.Ext(rel)
		if (ext != ".yml" && ext != ".yaml") || len(out) >= maxPipelineFiles || excluded(rel, h.exclude) {
			return
		}
		if st, err := h.repo.Lstat(rel); err != nil || !st.Mode().IsRegular() {
			return
		}
		p := Pipeline{File: rel, System: system}
		if src, ok := h.file(rel, maxPipelineBytes); ok {
			p.read(src)
		} else {
			p.Unread = "it is larger than 512 KiB or cannot be read"
		}
		out = append(out, p)
	}
	for _, rel := range h.list(".github/workflows") {
		add(rel, "GitHub Actions")
	}
	for _, rel := range h.list(".") {
		switch base := path.Base(rel); {
		case base == ".gitlab-ci.yml":
			add(rel, "GitLab CI")
		case strings.HasPrefix(base, "azure-pipelines"):
			add(rel, "Azure Pipelines")
		}
	}
	for _, dir := range []string{".azure-pipelines", "azure-pipelines"} {
		for _, rel := range h.list(dir) {
			add(rel, "Azure Pipelines")
		}
	}
	slices.SortFunc(out, func(a, b Pipeline) int { return strings.Compare(a.File, b.File) })
	return out
}

// yamlWalk reads a node tree within a budget.
type yamlWalk struct {
	nodes int
	over  bool
}

// node follows aliases and counts the visit; nil when the budget is spent.
func (w *yamlWalk) node(n *yaml.Node) *yaml.Node {
	for hops := 0; n != nil; hops++ {
		if w.nodes++; w.nodes > maxYAMLNodes || hops > maxYAMLDepth {
			w.over = true
			return nil
		}
		if n.Kind != yaml.AliasNode {
			return n
		}
		n = n.Alias
	}
	return nil
}

type yamlPair struct {
	key   string
	value *yaml.Node
}

// pairs are a mapping's entries in order, with merge keys (<<) expanded. An
// entry written out wins over a merged one.
func (w *yamlWalk) pairs(n *yaml.Node, depth int) []yamlPair {
	n = w.node(n)
	if n == nil || n.Kind != yaml.MappingNode || depth > maxYAMLDepth {
		return nil
	}
	var own, merged []yamlPair
	for i := 0; i+1 < len(n.Content) && !w.over; i += 2 {
		k := w.node(n.Content[i])
		if k == nil {
			break
		}
		if k.Value == "<<" {
			v := w.node(n.Content[i+1])
			if v == nil {
				break
			}
			list := []*yaml.Node{v}
			if v.Kind == yaml.SequenceNode {
				list = v.Content
			}
			for _, m := range list {
				merged = append(merged, w.pairs(m, depth+1)...)
			}
			continue
		}
		own = append(own, yamlPair{k.Value, n.Content[i+1]})
	}
	seen := map[string]bool{}
	for _, p := range own {
		seen[p.key] = true
	}
	for _, p := range merged {
		if !seen[p.key] {
			seen[p.key] = true
			own = append(own, p)
		}
	}
	return own
}

func (w *yamlWalk) get(n *yaml.Node, key string) *yaml.Node {
	for _, p := range w.pairs(n, 0) {
		if p.key == key {
			return w.node(p.value)
		}
	}
	return nil
}

// list is a sequence's items, or the node alone.
func (w *yamlWalk) list(n *yaml.Node) []*yaml.Node {
	n = w.node(n)
	if n == nil {
		return nil
	}
	if n.Kind != yaml.SequenceNode {
		return []*yaml.Node{n}
	}
	var out []*yaml.Node
	for _, c := range n.Content {
		if x := w.node(c); x != nil {
			out = append(out, x)
		}
	}
	return out
}

func (w *yamlWalk) scalar(n *yaml.Node) string {
	n = w.node(n)
	if n == nil || n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return ""
	}
	return n.Value
}

// scalars calls fn with every scalar under n and the key it is under.
func (w *yamlWalk) scalars(n *yaml.Node, key string, depth int, fn func(key, value string)) {
	n = w.node(n)
	if n == nil {
		return
	}
	if depth > maxYAMLDepth {
		w.over = true
		return
	}
	switch n.Kind {
	case yaml.ScalarNode:
		fn(key, n.Value)
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content) && !w.over; i += 2 {
			w.scalars(n.Content[i+1], n.Content[i].Value, depth+1, fn)
		}
	default:
		for _, c := range n.Content {
			if w.over {
				return
			}
			w.scalars(c, key, depth+1, fn)
		}
	}
}

func (p *Pipeline) read(src []byte) {
	var docs []*yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(src))
	for len(docs) < 4 {
		var n yaml.Node
		if err := dec.Decode(&n); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			p.Unread = "it is not valid YAML"
			return
		}
		if len(n.Content) == 1 {
			docs = append(docs, n.Content[0])
		}
	}
	w := &yamlWalk{}
	out := *p
	for _, doc := range docs {
		switch p.System {
		case "GitHub Actions":
			out.github(w, doc)
		case "GitLab CI":
			out.gitlab(w, doc)
		default:
			out.azure(w, doc)
		}
	}
	if w.over {
		p.Unread = "it expands to more than the tool reads"
		return
	}
	for _, list := range []*[]string{&out.Environments, &out.Secrets, &out.Groups} {
		slices.Sort(*list)
		*list = slices.Compact(*list)
	}
	slices.Sort(out.Triggers)
	out.Triggers = slices.Compact(out.Triggers)
	*p = out
}

var (
	expressionRE  = regexp.MustCompile(`\$\{\{.*?\}\}`)
	secretRefRE   = regexp.MustCompile(`\bsecrets(?:\.|\[\s*')([A-Za-z_][A-Za-z0-9_]{0,99})`)
	gitlabVarRE   = regexp.MustCompile(`\$\{?([A-Za-z_][A-Za-z0-9_]{0,99})`)
	azureMacroRE  = regexp.MustCompile(`\$\(([A-Za-z_][A-Za-z0-9_.]{0,99})\)`)
	secretNameRE  = regexp.MustCompile(`(?i)(token|secret|passw(or)?d|_key$|apikey|credential|_pat$)`)
	identifierRE  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,99}$`)
	gitlabSpecial = []string{"default", "include", "stages", "variables", "workflow", "image", "services", "cache", "before_script", "after_script", "spec"}
)

func (p *Pipeline) github(w *yamlWalk, doc *yaml.Node) {
	if name := w.scalar(w.get(doc, "name")); name != "" {
		p.Name = name
	}
	on := w.get(doc, "on")
	switch {
	case on == nil:
	case on.Kind == yaml.MappingNode:
		for _, e := range w.pairs(on, 0) {
			p.Triggers = append(p.Triggers, githubTrigger(w, e))
		}
	default:
		for _, n := range w.list(on) {
			p.Triggers = append(p.Triggers, w.scalar(n))
		}
	}
	for _, job := range w.pairs(w.get(doc, "jobs"), 0) {
		p.environment(w, w.get(job.value, "environment"))
		if w.scalar(w.get(job.value, "secrets")) == "inherit" {
			p.InheritsSecrets = true
		}
	}
	w.scalars(doc, "", 0, func(key, value string) {
		exprs := expressionRE.FindAllString(value, -1)
		if key == "if" {
			exprs = []string{value}
		}
		for _, e := range exprs {
			for _, m := range secretRefRE.FindAllStringSubmatch(e, -1) {
				p.Secrets = append(p.Secrets, m[1])
			}
		}
	})
}

// githubTrigger is an event with what narrows it.
func githubTrigger(w *yamlWalk, e yamlPair) string {
	var detail []string
	if e.key == "schedule" {
		for _, s := range w.list(e.value) {
			detail = append(detail, w.scalar(w.get(s, "cron")))
		}
	}
	for _, narrow := range []string{"branches", "tags", "paths"} {
		var values []string
		for _, n := range w.list(w.get(e.value, narrow)) {
			values = append(values, w.scalar(n))
		}
		if len(values) > 0 {
			detail = append(detail, narrow+": "+strings.Join(values, ", "))
		}
	}
	if len(detail) == 0 {
		return e.key
	}
	return e.key + " (" + strings.Join(detail, "; ") + ")"
}

// environment adds an environment given as a name or as {name: ...}.
func (p *Pipeline) environment(w *yamlWalk, n *yaml.Node) {
	if n != nil && n.Kind == yaml.MappingNode {
		n = w.get(n, "name")
	}
	if name := w.scalar(n); name != "" {
		p.Environments = append(p.Environments, name)
	}
}

func (p *Pipeline) gitlab(w *yamlWalk, doc *yaml.Node) {
	if name := w.scalar(w.get(w.get(doc, "workflow"), "name")); name != "" {
		p.Name = name
	}
	defined := map[string]bool{}
	variables := func(n *yaml.Node) {
		for _, v := range w.pairs(w.get(n, "variables"), 0) {
			defined[v.key] = true
		}
	}
	rules := func(n *yaml.Node) {
		for _, r := range w.list(w.get(n, "rules")) {
			if cond := w.scalar(w.get(r, "if")); cond != "" {
				p.Triggers = append(p.Triggers, "rule: "+cond)
			}
		}
	}
	variables(doc)
	rules(w.get(doc, "workflow"))
	var used []string
	for _, e := range w.pairs(doc, 0) {
		if e.key == "include" {
			p.Includes = true
		}
		w.scalars(e.value, e.key, 0, func(_, value string) {
			for _, m := range gitlabVarRE.FindAllStringSubmatch(value, -1) {
				used = append(used, m[1])
			}
		})
		if slices.Contains(gitlabSpecial, e.key) || strings.HasPrefix(e.key, ".") {
			continue
		}
		job := w.node(e.value)
		variables(job)
		rules(job)
		for _, only := range w.list(w.get(job, "only")) {
			if ref := w.scalar(only); ref != "" {
				p.Triggers = append(p.Triggers, "only: "+ref)
			}
		}
		p.environment(w, w.get(job, "environment"))
		for _, s := range w.pairs(w.get(job, "secrets"), 0) {
			if identifierRE.MatchString(s.key) {
				p.Secrets = append(p.Secrets, s.key)
			}
		}
	}
	for _, name := range used {
		if secretNameRE.MatchString(name) && !defined[name] && !strings.HasPrefix(name, "CI_") {
			p.Secrets = append(p.Secrets, name)
		}
	}
}

func (p *Pipeline) azure(w *yamlWalk, doc *yaml.Node) {
	for _, key := range []string{"trigger", "pr"} {
		n := w.get(doc, key)
		if n == nil {
			continue
		}
		event := map[string]string{"trigger": "push", "pr": "pull request"}[key]
		if n.Kind == yaml.MappingNode {
			n = w.get(w.get(n, "branches"), "include")
		}
		var branches []string
		for _, b := range w.list(n) {
			branches = append(branches, w.scalar(b))
		}
		switch {
		case len(branches) == 1 && branches[0] == "none":
		case len(branches) == 0:
			p.Triggers = append(p.Triggers, event)
		default:
			p.Triggers = append(p.Triggers, event+" ("+strings.Join(branches, ", ")+")")
		}
	}
	for _, s := range w.list(w.get(doc, "schedules")) {
		if cron := w.scalar(w.get(s, "cron")); cron != "" {
			p.Triggers = append(p.Triggers, "schedule ("+cron+")")
		}
	}
	// Variable groups, deployment environments and macros can be at the top or
	// in any stage or job.
	var find func(n *yaml.Node, depth int)
	find = func(n *yaml.Node, depth int) {
		n = w.node(n)
		if n == nil {
			return
		}
		if depth > maxYAMLDepth {
			w.over = true
			return
		}
		if n.Kind != yaml.MappingNode {
			for _, c := range n.Content {
				if !w.over {
					find(c, depth+1)
				}
			}
			return
		}
		for _, e := range w.pairs(n, 0) {
			switch e.key {
			case "group":
				if g := w.scalar(e.value); g != "" {
					p.Groups = append(p.Groups, g)
				}
			case "environment":
				before := len(p.Environments)
				p.environment(w, w.node(e.value))
				if len(p.Environments) > before { // "name.resource" is the environment name
					last := &p.Environments[len(p.Environments)-1]
					*last, _, _ = strings.Cut(*last, ".")
				}
			}
			find(e.value, depth+1)
		}
	}
	find(doc, 0)
	w.scalars(doc, "", 0, func(_, value string) {
		for _, m := range azureMacroRE.FindAllStringSubmatch(value, -1) {
			if secretNameRE.MatchString(m[1]) && !strings.HasPrefix(m[1], "System.") {
				p.Secrets = append(p.Secrets, m[1])
			}
		}
	})
}
