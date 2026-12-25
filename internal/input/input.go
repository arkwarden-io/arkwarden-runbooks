// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// Options say where to read from. Repo is the repository root; Inventory and
// Graph are optional paths to ArkWarden Import's inventory/v1 and graph/v1
// files.
type Options struct {
	Repo, Inventory, Graph string
	// Exclude lists paths, relative to Repo, that are not read: a file or
	// directory path or a path.Match pattern such as "templates" or
	// "*/fixtures". A directory excludes everything under it. node_modules
	// directories are always left out.
	Exclude []string
	// Warn receives a line for each Terraform file that was skipped. Nil means
	// standard error.
	Warn io.Writer
}

// Load reads the Terraform under o.Repo (syntax only; of the attribute
// values it keeps only names) and, when given, the inventory and graph files, and returns the
// estate. The result is the same for the same inputs.
func Load(o Options) (*estate.Estate, error) {
	if o.Repo == "" {
		o.Repo = "."
	}
	if st, err := os.Stat(o.Repo); err != nil {
		return nil, fmt.Errorf("repository: %w", err)
	} else if !st.IsDir() {
		return nil, fmt.Errorf("repository %s is not a directory", o.Repo)
	}
	var g graphDoc
	var inv inventoryDoc
	if o.Graph != "" {
		if err := readGraph(o.Graph, &g); err != nil {
			return nil, err
		}
	}
	if o.Inventory != "" {
		if err := readInventory(o.Inventory, &inv); err != nil {
			return nil, err
		}
	}
	if g.Cloud != "" && inv.Cloud != "" && g.Cloud != inv.Cloud {
		return nil, fmt.Errorf("graph is for %s but inventory is for %s", g.Cloud, inv.Cloud)
	}
	cfgs, roots, err := readTerraform(o)
	if err != nil {
		return nil, err
	}
	gi := newGraphIndex(&g)
	gi.roots = roots
	tags := map[[2]string]map[string]string{}
	for _, r := range inv.Resources {
		if len(r.Tags) > 0 {
			tags[[2]string{r.Type, r.ID}] = r.Tags
		}
	}

	envs := map[string]*estate.Environment{}
	envRoots := map[string]map[string]bool{}
	envAccounts := map[string]map[string]bool{}
	env := func(name string) *estate.Environment {
		e := envs[name]
		if e == nil {
			e = &estate.Environment{Name: name}
			envs[name] = e
			envRoots[name] = map[string]bool{}
			envAccounts[name] = map[string]bool{}
		}
		return e
	}
	providers := map[string]int{}
	inventory := newInventoryIndex(&inv)
	entries := map[string]map[int]inventoryResource{} // environment -> resource index

	for _, root := range roots {
		b, err := expand(cfgs, root)
		if err != nil {
			return nil, err
		}
		single := len(roots) == 1
		rootEnv := gi.rootEnv(root, single)
		if rootEnv == "" {
			rootEnv = majorityEnv(gi, b.resources, root, single)
		}
		if rootEnv == "" {
			rootEnv = dirEnv(root)
		}
		envOf := map[string]string{}
		for _, r := range b.resources {
			name := rootEnv
			n, ok := gi.locate(&r, root, single)
			var entry inventoryResource
			found := false
			if ok {
				if n.Environment != "" {
					name = n.Environment
				}
				r.Account, r.Region = n.Account, n.Region
				r.Tags = tags[[2]string{n.Type, n.ID}]
				env(name)
				envAccounts[name][n.Account] = true
				if entry, found = inventory[[3]string{n.Type, n.ID, n.Account}]; found {
					entry.apply(&r)
				}
			}
			e := env(name)
			if found {
				if entries[name] == nil {
					entries[name] = map[int]inventoryResource{}
				}
				entries[name][len(e.Resources)] = entry
			}
			e.Resources = append(e.Resources, r)
			envRoots[name][root] = true
			envOf[r.Address] = name
			providers[r.Provider]++
		}
		for _, m := range b.modules {
			e := env(rootEnv)
			e.Modules = append(e.Modules, m)
			envRoots[rootEnv][root] = true
			envOf[m.Address] = rootEnv
		}
		for _, ed := range b.edges {
			if from, ok := envOf[ed.From]; ok && envOf[ed.To] == from {
				envs[from].Edges = append(envs[from].Edges, ed)
			}
		}
	}
	if len(envs) == 0 {
		env("default")
	}

	attachOthers(envs, envAccounts, &inv, entries)
	omitted := omissions(&inv, gi)
	out := &estate.Estate{Cloud: cloud(g.Cloud, inv.Cloud, providers), Repo: path.Clean(strings.ReplaceAll(o.Repo, "\\", "/"))}
	if err := addEnvironments(o.Warn, out, cfgs, envs, envRoots, envAccounts, omitted); err != nil {
		return nil, err
	}
	return out, nil
}

// addEnvironments completes the environments and adds them to out, sorted.
func addEnvironments(warn io.Writer, out *estate.Estate, cfgs map[string]*dirConfig, envs map[string]*estate.Environment, envRoots, envAccounts map[string]map[string]bool, omitted []estate.Omission) error {
	if warn == nil {
		warn = os.Stderr
	}
	names := make([]string, 0, len(envs))
	for n := range envs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		e := envs[n]
		for r := range envRoots[n] {
			e.Roots = append(e.Roots, r)
		}
		sort.Strings(e.Roots)
		e.Backends = backends(cfgs, e.Roots)
		// Root modules that no directory or graph tells apart share the default
		// environment, which may be more than the reader means.
		if n == "default" && len(e.Roots) > 1 {
			fmt.Fprintf(warn, "warning: %d root modules share the environment %q (%s): if they are separate environments, put each under envs/<name>\n",
				len(e.Roots), n, plain(strings.Join(e.Roots, ", ")))
		}
		if !envRE.MatchString(n) {
			return fmt.Errorf("environment %q (root %s) cannot be used as a directory name", n, strings.Join(e.Roots, ", "))
		}
		sortEnv(e)
		attachOmissions(e, omitted, envAccounts, n)
		out.Environments = append(out.Environments, *e)
	}
	return nil
}

// readTerraform scans the repository and returns the configuration of each
// directory and the root module directories. Files it skipped are warned about
// (Options.Warn); a skipped file that matters is an error.
func readTerraform(o Options) (map[string]*dirConfig, []string, error) {
	exclude, err := cleanExcludes(o.Exclude)
	if err != nil {
		return nil, nil, err
	}
	cfgs, skipped, err := scan(o.Repo, exclude)
	if err != nil {
		return nil, nil, err
	}
	roots := findRoots(cfgs)
	if err := checkReadable(cfgs, roots, skipped); err != nil {
		return nil, nil, err
	}
	warn := o.Warn
	if warn == nil {
		warn = os.Stderr
	}
	for _, sk := range skipped {
		fmt.Fprintf(warn, "warning: skipped %s: %s\n", plain(sk.Rel), plain(sk.Reason))
	}
	return cfgs, roots, nil
}

// attachOmissions gives e the omissions of the accounts it owns, and those of
// accounts no environment owns, sorted.
func attachOmissions(e *estate.Environment, omitted []estate.Omission, envAccounts map[string]map[string]bool, name string) {
	for _, om := range omitted {
		if envAccounts[name][om.Account] || !accountKnown(envAccounts, om.Account) {
			e.Omitted = append(e.Omitted, om)
		}
	}
	sort.Slice(e.Omitted, func(i, j int) bool {
		a, b := e.Omitted[i], e.Omitted[j]
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Reason != b.Reason {
			return a.Reason < b.Reason
		}
		return a.Account < b.Account
	})
}

// accountKnown reports whether any environment's graph resources are in the account.
func accountKnown(envAccounts map[string]map[string]bool, account string) bool {
	for _, set := range envAccounts {
		if set[account] {
			return true
		}
	}
	return false
}

// omissions are the inventory resources that are not managed and that the
// graph (when given) did not import.
func omissions(inv *inventoryDoc, gi *graphIndex) []estate.Omission {
	var out []estate.Omission
	for _, r := range inv.Resources {
		if r.Status == "managed" || heldKind(r.Owner) != "" || gi.imported[[2]string{r.Type, r.ID}] {
			continue
		}
		out = append(out, estate.Omission{Type: r.Type, ID: r.ID, Reason: reason(r.Status, r.Owner), Account: r.Account})
	}
	return out
}

func reason(status, owner string) string {
	switch owner {
	case "cloudformation":
		return "managed by CloudFormation"
	case "other_tool":
		return "managed by another tool"
	case "cloud":
		return "created by the cloud provider"
	}
	if status == "other_iac" {
		return "managed by another infrastructure-as-code tool"
	}
	return "not managed by Terraform"
}

func cloud(g, inv string, providers map[string]int) string {
	if g != "" {
		return g
	}
	if inv != "" {
		return inv
	}
	counts := map[string]int{}
	for p, n := range providers {
		switch p {
		case "aws":
			counts["aws"] += n
		case "azurerm", "azapi", "azuread":
			counts["azure"] += n
		case "google", "google-beta":
			counts["google"] += n
		}
	}
	best, bestN := "", 0
	for c, n := range counts {
		if n > bestN || (n == bestN && c < best) {
			best, bestN = c, n
		}
	}
	return best
}

func sortEnv(e *estate.Environment) {
	sort.Slice(e.Resources, func(i, j int) bool {
		a, b := e.Resources[i], e.Resources[j]
		if a.Address != b.Address {
			return a.Address < b.Address
		}
		return a.Root < b.Root
	})
	sort.Slice(e.Modules, func(i, j int) bool {
		a, b := e.Modules[i], e.Modules[j]
		if a.Address != b.Address {
			return a.Address < b.Address
		}
		return a.Root < b.Root
	})
	sort.Slice(e.Edges, func(i, j int) bool {
		a, b := e.Edges[i], e.Edges[j]
		if a.From != b.From {
			return a.From < b.From
		}
		return a.To < b.To
	})
	// An edge can arise in two roots of one environment; keep one.
	out := e.Edges[:0]
	for i, ed := range e.Edges {
		if i == 0 || ed != e.Edges[i-1] {
			out = append(out, ed)
		}
	}
	e.Edges = out
}

// findRoots returns the directories that declare resources or module calls
// and are not called as a local module by another directory.
func findRoots(cfgs map[string]*dirConfig) []string {
	called := map[string]bool{}
	for _, c := range cfgs {
		for _, m := range c.Modules {
			if isLocalSource(m.Source) {
				called[path.Join(c.Dir, m.Source)] = true
			}
		}
	}
	var roots []string
	for d := range cfgs {
		if !called[d] {
			roots = append(roots, d)
		}
	}
	sort.Strings(roots)
	return roots
}

type built struct {
	resources []estate.Resource
	modules   []estate.Module
	edges     []estate.Edge
}

// Limits on expanding one root's local modules. A real configuration is a few
// levels deep and a few thousand resources; a repository that calls modules
// twice per level doubles the count at every level.
const (
	maxModuleDepth = 32
	maxInstances   = 50000 // resources plus module calls, per root
)

// expand instantiates a root: its own resources and module calls, and those
// of the local modules it calls, with full addresses. It fails when a module
// calls itself, directly or not, when modules nest deeper than maxModuleDepth
// or when the root expands to more than maxInstances.
func expand(cfgs map[string]*dirConfig, root string) (built, error) {
	var b built
	var failed error
	count := 0
	var moves []moveDecl // of every module instance, as full addresses
	var walk func(dir, prefix, instPrefix, mod string, stack []string, sc *scope)
	walk = func(dir, prefix, instPrefix, mod string, stack []string, sc *scope) {
		cfg := cfgs[dir]
		for _, m := range cfg.Moves {
			moves = append(moves, moveDecl{prefix + m.From, prefix + m.To})
		}
		have := map[string]bool{}
		for _, r := range cfg.Resources {
			have[r.Type+"."+r.Name] = true
		}
		for _, m := range cfg.Modules {
			have["module."+m.Name] = true
		}
		link := func(from string, refs []string) {
			for _, to := range resolve(cfg, have, refs) {
				if prefix+to != from {
					b.edges = append(b.edges, estate.Edge{From: from, To: prefix + to})
				}
			}
		}
		for _, r := range cfg.Resources {
			if failed != nil {
				return
			}
			if count++; count > maxInstances {
				failed = fmt.Errorf("root module %s expands to more than %d resources and module calls: its local modules call each other too often", root, maxInstances)
				return
			}
			addr := prefix + r.Type + "." + r.Name
			res := estate.Resource{
				Address: addr, Type: r.Type, Provider: providerOf(r.Type),
				File: r.File, Line: r.Line, Module: mod, Root: root,
				Names: sc.names(r.Naming, prefix),
			}
			inst := instPrefix + r.Type + "." + r.Name
			if r.Indexed {
				inst += estate.InstanceKey
			}
			if inst != addr {
				res.Instance = inst
			}
			b.resources = append(b.resources, res)
			link(addr, r.Refs)
		}
		for _, m := range cfg.Modules {
			if failed != nil {
				return
			}
			if count++; count > maxInstances {
				failed = fmt.Errorf("root module %s expands to more than %d resources and module calls: its local modules call each other too often", root, maxInstances)
				return
			}
			addr := prefix + "module." + m.Name
			b.modules = append(b.modules, estate.Module{
				Address: addr, Source: m.Source, Version: m.Version, File: m.File, Line: m.Line, Root: root,
			})
			link(addr, m.Refs)
			if !isLocalSource(m.Source) {
				continue
			}
			target := path.Join(dir, m.Source)
			if _, ok := cfgs[target]; !ok {
				continue
			}
			if contains(stack, target) {
				failed = fmt.Errorf("root module %s: module %s in %s calls %s again (%s)", root, m.Name, dir, target, strings.Join(append(stack[:len(stack):len(stack)], target), " -> "))
				return
			}
			if len(stack) >= maxModuleDepth {
				failed = fmt.Errorf("root module %s: local modules nest more than %d levels deep at %s", root, maxModuleDepth, addr)
				return
			}
			inst := instPrefix + "module." + m.Name
			if m.Indexed {
				inst += estate.InstanceKey
			}
			walk(target, addr+".", inst+".", addr, append(stack[:len(stack):len(stack)], target), &scope{cfg: cfgs[target], parent: sc, args: m.Args})
		}
	}
	walk(root, "", "", "", []string{root}, &scope{cfg: cfgs[root]})
	current := map[string]bool{}
	for _, r := range b.resources {
		current[r.Address] = true
	}
	for i := range b.resources {
		b.resources[i].Earlier = earlier(b.resources[i].Address, moves, current)
	}
	return b, failed
}

// checkReadable fails when a Terraform file that could not be read matters:
// it is in a directory the roots use (a root, or a module one calls), or
// there is no root at all, so the estate would be empty. A file elsewhere,
// such as intentionally broken HCL under tests/, is only warned about. It also
// fails when directories with configuration are called only by each other.
func checkReadable(cfgs map[string]*dirConfig, roots []string, skipped []skippedFile) error {
	used := map[string]bool{}
	var visit func(dir string)
	visit = func(dir string) {
		if used[dir] {
			return
		}
		used[dir] = true
		if cfg := cfgs[dir]; cfg != nil {
			for _, m := range cfg.Modules {
				if isLocalSource(m.Source) {
					visit(path.Join(dir, m.Source))
				}
			}
		}
	}
	for _, r := range roots {
		visit(r)
	}
	var dirs []string
	for d := range cfgs {
		if !used[d] {
			dirs = append(dirs, d)
		}
	}
	if len(dirs) > 0 {
		sort.Strings(dirs)
		return fmt.Errorf("local modules call each other in a cycle, with no root module that uses them: %s", plain(strings.Join(dirs, ", ")))
	}
	for _, sk := range skipped {
		if len(roots) == 0 || (sk.Unreadable && used[path.Dir(sk.Rel)]) {
			return fmt.Errorf("cannot use %s: %s", plain(sk.Rel), plain(sk.Reason))
		}
	}
	return nil
}

// resolve turns references into the resources and module calls of the
// directory they name, following locals.
func resolve(cfg *dirConfig, have map[string]bool, refs []string) []string {
	seen := map[string]bool{}
	var out []string
	var visit func(ref string)
	visit = func(ref string) {
		if seen[ref] {
			return
		}
		seen[ref] = true
		if name, ok := strings.CutPrefix(ref, "local."); ok {
			for _, r := range cfg.Locals[name] {
				visit(r)
			}
			return
		}
		if have[ref] {
			out = append(out, ref)
		}
	}
	for _, r := range refs {
		visit(r)
	}
	sort.Strings(out)
	return out
}

func providerOf(typ string) string {
	p, _, _ := strings.Cut(typ, "_")
	return p
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// dirEnv names the environment a root directory implies: envs/<name>,
// environments/<name> or vars/<name>; otherwise "default".
func dirEnv(root string) string {
	parts := strings.Split(root, "/")
	for i := len(parts) - 2; i >= 0; i-- {
		switch parts[i] {
		case "envs", "environments", "vars":
			return parts[i+1]
		}
	}
	return "default"
}

// majorityEnv is the environment graph/v1 gives most of a root's resources.
func majorityEnv(gi *graphIndex, rs []estate.Resource, root string, single bool) string {
	counts := map[string]int{}
	for _, r := range rs {
		if n, ok := gi.lookup(r.Address, root, single); ok && n.Environment != "" {
			counts[n.Environment]++
		}
	}
	return top(counts)
}

func top(counts map[string]int) string {
	best, bestN := "", 0
	for k, n := range counts {
		if n > bestN || (n == bestN && k < best) {
			best, bestN = k, n
		}
	}
	return best
}

// graphIndex finds graph/v1 nodes by address and root.
type graphIndex struct {
	byAddr   map[string][]graphNode
	nodes    []graphNode
	imported map[[2]string]bool // (type, id) of the resource nodes
	roots    []string           // the repository's root modules, once known
}

func newGraphIndex(g *graphDoc) *graphIndex {
	gi := &graphIndex{byAddr: map[string][]graphNode{}, imported: map[[2]string]bool{}}
	gi.nodes = append(gi.nodes, g.Nodes...)
	sort.SliceStable(gi.nodes, func(i, j int) bool {
		a, b := gi.nodes[i], gi.nodes[j]
		if a.Root != b.Root {
			return a.Root < b.Root
		}
		if a.Address != b.Address {
			return a.Address < b.Address
		}
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		return a.ID < b.ID
	})
	for _, n := range gi.nodes {
		if n.Kind != "resource" {
			continue
		}
		gi.imported[[2]string{n.Type, n.ID}] = true
		if n.Address != "" && g.Redac.Addresses != "hashed" && g.Redac.Addresses != "dropped" {
			gi.byAddr[n.Address] = append(gi.byAddr[n.Address], n)
		}
	}
	return gi
}

// matchRoot compares a graph root (relative to the importer's output
// directory) with a repository root: equal, or one ends in the other.
func matchRoot(graphRoot, root string, single bool) bool {
	if graphRoot == "" {
		return false
	}
	a, b := path.Clean(graphRoot), path.Clean(root)
	switch {
	case a == b:
		return true
	case a == "." && single:
		return true
	case a == "." || b == ".":
		return false
	}
	return strings.HasSuffix(a, "/"+b) || strings.HasSuffix(b, "/"+a)
}

func (gi *graphIndex) lookup(addr, root string, single bool) (graphNode, bool) {
	c := gi.byAddr[addr]
	for _, n := range c {
		if matchRoot(n.Root, root, single) {
			return n, true
		}
	}
	// A lone node whose root names none of the repository's roots (the graph
	// was made in another layout) is still taken; one that belongs to another
	// root is not: the same module called from two roots must not be placed in
	// the environment of the root Import read it from.
	if len(c) == 1 && !gi.namesRoot(c[0].Root, single) {
		return c[0], true
	}
	return graphNode{}, false
}

func (gi *graphIndex) namesRoot(graphRoot string, single bool) bool {
	for _, r := range gi.roots {
		if matchRoot(graphRoot, r, single) {
			return true
		}
	}
	return false
}

func (gi *graphIndex) rootEnv(root string, single bool) string {
	counts := map[string]int{}
	for _, n := range gi.nodes {
		if n.Environment != "" && matchRoot(n.Root, root, single) {
			counts[n.Environment]++
		}
	}
	return top(counts)
}
