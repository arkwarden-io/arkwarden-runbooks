// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// overview holds what the overview sections share.
type overview struct {
	e        *estate.Estate
	env      estate.Environment
	cloud    string
	res      []estate.Resource
	mods     []estate.Module
	byArea   map[string][]estate.Resource
	areas    []string
	roots    []counted // root directory and its resources
	accounts []counted
	regions  []counted
	global   int // resources without a region
	b        strings.Builder
}

// Overview writes the architecture overview of one environment as Markdown:
// what it contains, where it runs, its module calls, a diagram of how the
// pieces reference each other, and the dependencies that matter most.
func Overview(w io.Writer, e *estate.Estate, env estate.Environment) error {
	o := newOverview(e, env)
	fmt.Fprintf(&o.b, "# Architecture overview: %s\n\n", md.Code(env.Name))
	if len(o.res) == 0 && len(o.mods) == 0 {
		o.writeEmpty()
	} else {
		o.writeSummary()
		o.writeAreas()
		o.writeRoots()
		o.writeWhere()
		o.writeModules()
		o.writeDiagramAndDependencies()
	}
	o.writeOmitted()
	_, err := io.WriteString(w, o.b.String())
	return err
}

func newOverview(e *estate.Estate, env estate.Environment) *overview {
	o := &overview{e: e, env: env, res: sortedResources(env), mods: sortedModules(env)}
	if e != nil {
		o.cloud = envCloud(e.Cloud, env)
	}
	o.byArea, o.areas = groupByArea(o.res)
	var roots, accounts, regions []string
	for _, r := range o.res {
		roots = append(roots, normRoot(r.Root))
		if r.Account != "" {
			accounts = append(accounts, r.Account)
		}
		if r.Region == "" {
			o.global++
		} else {
			regions = append(regions, r.Region)
		}
	}
	o.roots, o.accounts, o.regions = tally(roots), tally(accounts), tally(regions)
	// Roots with no resources still count: list the ones the environment names.
	have := map[string]bool{}
	for _, c := range o.roots {
		have[c.Name] = true
	}
	for _, r := range env.Roots {
		if n := normRoot(r); !have[n] {
			have[n] = true
			o.roots = append(o.roots, counted{n, 0})
		}
	}
	sort.SliceStable(o.roots, func(i, j int) bool { return o.roots[i].Name < o.roots[j].Name })
	return o
}

func (o *overview) writeEmpty() {
	fmt.Fprintf(&o.b, "%s has no resources and no module calls in code.", md.Code(o.env.Name))
	if roots := o.rootNames(); len(roots) > 0 {
		if len(roots) == 1 {
			fmt.Fprintf(&o.b, " Its root module (%s) declares nothing yet.", roots[0])
		} else {
			fmt.Fprintf(&o.b, " Its %d root modules (%s) declare nothing yet.", len(roots), joinList(roots))
		}
	}
	o.b.WriteString("\n\n")
}

// rootNames are the roots formatted for prose.
func (o *overview) rootNames() []string {
	out := make([]string, len(o.roots))
	for i, r := range o.roots {
		out[i] = rootRef(r.Name)
	}
	return out
}

func (o *overview) writeSummary() {
	noun := "an environment"
	if c := cloudName(o.cloud); c != "" {
		noun = "a" + vowel(c) + " " + c + " environment"
	}
	fmt.Fprintf(&o.b, "%s is %s: %s and %s, declared in %s (%s).",
		md.Code(o.env.Name), noun, plural(len(o.res), "resource"), plural(len(o.mods), "module call"),
		plural(len(o.roots), "root module"), joinList(o.rootNames()))
	if len(o.accounts) > 0 {
		fmt.Fprintf(&o.b, " It spans %s %s.", accountNoun(o.cloud)+plurSuffix(len(o.accounts)), joinList(codes(names(o.accounts))))
	}
	if len(o.regions) > 0 {
		fmt.Fprintf(&o.b, " Resources are placed in %s %s", "region"+plurSuffix(len(o.regions)), joinList(codes(names(o.regions))))
		if o.global > 0 {
			fmt.Fprintf(&o.b, ", and %d have no region", o.global)
		}
		o.b.WriteString(".")
	}
	o.b.WriteString(" " + o.areaSentence() + "\n\n")
}

func vowel(s string) string {
	if s != "" && strings.ContainsRune("AEIOUaeiou", rune(s[0])) {
		return "n"
	}
	return ""
}

func plurSuffix(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// areaSentence says how the environment divides between service areas. It
// says "mostly" only when the areas it names hold most of the resources, and
// names areas that tie as one group, so that it never ranks one above another
// by chance.
func (o *overview) areaSentence() string {
	if len(o.res) == 0 {
		return "It has module calls but no resources declared directly."
	}
	type group struct {
		areas []string
		n     int // resources in each area of the group
	}
	var groups []group
	counts := map[string]int{}
	for _, a := range o.areas {
		counts[a] = len(o.byArea[a])
	}
	sorted := append([]string(nil), o.areas...)
	sort.SliceStable(sorted, func(i, j int) bool { return counts[sorted[i]] > counts[sorted[j]] })
	for _, a := range sorted {
		if last := len(groups) - 1; last >= 0 && groups[last].n == counts[a] {
			groups[last].areas = append(groups[last].areas, a)
			continue
		}
		groups = append(groups, group{areas: []string{a}, n: counts[a]})
	}
	if len(sorted) == 1 {
		return fmt.Sprintf("All of it is %s.", sorted[0])
	}
	if len(groups) == 1 {
		switch {
		case len(sorted) == 2:
			return fmt.Sprintf("By service area it is split evenly between %s (%d each).", joinList(sorted), groups[0].n)
		case len(sorted) == 3:
			return fmt.Sprintf("By service area it is split evenly across %s (%d each).", joinList(sorted), groups[0].n)
		}
		return fmt.Sprintf("By service area it is spread evenly across %d areas (%d each).", len(sorted), groups[0].n)
	}
	// Name whole groups of tied areas, up to three areas, and at least one group.
	var named []group
	shown, held := 0, 0
	for _, g := range groups {
		if len(named) > 0 && shown+len(g.areas) > 3 {
			break
		}
		named = append(named, g)
		shown += len(g.areas)
		held += len(g.areas) * g.n
	}
	parts := make([]string, len(named))
	for i, g := range named {
		if len(g.areas) == 1 {
			parts[i] = fmt.Sprintf("%s (%d)", g.areas[0], g.n)
		} else {
			parts[i] = fmt.Sprintf("%s (%d each)", joinList(g.areas), g.n)
		}
	}
	list := joinList(parts)
	if len(named) > 1 && len(named[0].areas)+len(named[len(named)-1].areas) > 2 {
		list = parts[0] + ", then " + joinList(parts[1:])
	}
	if held*10 >= len(o.res)*6 {
		return fmt.Sprintf("By service area it is mostly %s.", list)
	}
	return fmt.Sprintf("By service area it is spread over %d areas, led by %s.", len(sorted), list)
}

func (o *overview) writeAreas() {
	if len(o.res) == 0 {
		return
	}
	o.b.WriteString("## What it contains\n\n")
	for _, a := range o.areas {
		var types []string
		for _, t := range tally(typesOf(o.byArea[a])) {
			types = append(types, fmt.Sprintf("%s (%d)", md.Code(t.Name), t.Count))
		}
		fmt.Fprintf(&o.b, "- **%s** (%d): %s\n", a, len(o.byArea[a]), joinList(types))
	}
	o.b.WriteString("\n")
}

func typesOf(rs []estate.Resource) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Type
	}
	return out
}

func (o *overview) writeRoots() {
	o.b.WriteString("## Roots\n\n")
	mods := map[string]int{}
	for _, m := range o.mods {
		mods[normRoot(m.Root)]++
	}
	for _, r := range o.roots {
		fmt.Fprintf(&o.b, "- %s: %s, %s\n", ucfirst(rootRef(r.Name)), plural(r.Count, "resource"), plural(mods[r.Name], "module call"))
	}
	o.b.WriteString("\n")
}

func (o *overview) writeWhere() {
	if len(o.accounts) == 0 && len(o.regions) == 0 {
		o.b.WriteString("## Accounts and regions\n\nNeither the Terraform nor the inventory names an account or region for these resources.\n\n")
		return
	}
	o.b.WriteString("## Accounts and regions\n\n")
	list := func(label string, cs []counted) {
		if len(cs) == 0 {
			return
		}
		var items []string
		for _, c := range cs {
			items = append(items, fmt.Sprintf("%s (%d)", md.Code(c.Name), c.Count))
		}
		fmt.Fprintf(&o.b, "- %s: %s\n", label, strings.Join(items, ", "))
	}
	list(ucfirst(accountNoun(o.cloud))+"s", o.accounts)
	list("Regions", o.regions)
	if o.global > 0 && len(o.regions) > 0 {
		fmt.Fprintf(&o.b, "- Without a region: %d\n", o.global)
	}
	o.b.WriteString("\n")
}

// moduleVersion describes how a module call is pinned.
func moduleVersion(m estate.Module) string {
	switch {
	case m.Version != "":
		return m.Version
	case strings.HasPrefix(m.Source, "./") || strings.HasPrefix(m.Source, "../") || strings.HasPrefix(m.Source, "/"):
		return "local"
	case strings.Contains(m.Source, "ref="):
		return "pinned in source"
	}
	return "unpinned"
}

func (o *overview) writeModules() {
	o.b.WriteString("## Module calls\n\n")
	if len(o.mods) == 0 {
		o.b.WriteString("There are no module calls: every resource is declared directly in a root module.\n\n")
		return
	}
	// A module call is one per root module: the same address in two roots is
	// two calls, each with the resources of its own root.
	size := map[placed]int{}
	for _, m := range o.mods {
		for _, r := range o.res {
			if normRoot(r.Root) == normRoot(m.Root) && (r.Module == m.Address || strings.HasPrefix(r.Module, m.Address+".")) {
				size[placed{normRoot(m.Root), m.Address}]++
			}
		}
	}
	o.b.WriteString("| Module | Source | Version | Resources | Declared in |\n| --- | --- | --- | --- | --- |\n")
	for _, m := range o.mods {
		fmt.Fprintf(&o.b, "| %s | %s | %s | %d | %s |\n",
			md.CellCode(m.Address), md.CellCode(dash(m.Source)), md.Text(moduleVersion(m)), size[placed{normRoot(m.Root), m.Address}], fileLink(m.File, m.Line))
	}
	o.b.WriteString("\n")
}

func (o *overview) writeDiagramAndDependencies() {
	g := buildGraph(o.env, o.res)
	nodes, edges, f := g.fold()
	if len(nodes) == 0 {
		return
	}
	o.b.WriteString("## How the pieces connect\n\n")
	o.b.WriteString("Square boxes are module calls. Rounded boxes are the resources a root declares directly, grouped by service area. An arrow means the first references the second.\n\n")
	if f.groups > 0 {
		fmt.Fprintf(&o.b, "To keep the diagram readable it shows the %d largest of %d groups; the other %s (%s) are folded into one box. The dependencies below are counted before folding.\n\n",
			maxNodes-1, len(g.nodes), plural(f.groups, "group"), plural(f.resources, "resource"))
	}
	writeMermaid(&o.b, nodes, edges)
	o.b.WriteString("\n## Main dependencies\n\n")
	o.writeDependencies(g)
}

func (o *overview) writeDependencies(g *graph) {
	if len(g.edges) == 0 {
		o.b.WriteString("The configuration records no references between these groups, so the diagram shows them without arrows.\n\n")
		return
	}
	users := map[string][]string{}
	for _, l := range g.edges {
		users[l.to] = append(users[l.to], l.from)
	}
	targets := make([]string, 0, len(users))
	for t := range users {
		targets = append(targets, t)
	}
	sort.Slice(targets, func(i, j int) bool {
		if len(users[targets[i]]) != len(users[targets[j]]) {
			return len(users[targets[i]]) > len(users[targets[j]])
		}
		return targets[i] < targets[j]
	})
	for i, t := range targets {
		if i == maxListed {
			fmt.Fprintf(&o.b, "\n%s referenced by at least one other group are not listed.\n", plural(len(targets)-maxListed, "further group"))
			break
		}
		var from []string
		for _, u := range users[t] {
			from = append(from, g.nodes[u].display())
		}
		fmt.Fprintf(&o.b, "- %s %s referenced by %s.\n", ucfirst(g.nodes[t].display()), isAre(g.nodes[t]), joinList(from))
	}
	o.b.WriteString("\n")
}

func isAre(n *node) string {
	if n.module {
		return "is"
	}
	return "are"
}

func (o *overview) writeOmitted() {
	if len(o.env.Omitted) == 0 {
		return
	}
	var kinds []string
	for _, c := range tally(omittedTypes(o.env.Omitted)) {
		kinds = append(kinds, fmt.Sprintf("%s (%d)", md.Code(c.Name), c.Count))
	}
	fmt.Fprintf(&o.b, "## Not in code\n\nArkWarden Import found %s it did not bring into code: %s. The [catalogue](catalogue.md#%s) lists each one with its reason.\n",
		plural(len(o.env.Omitted), "resource"), joinList(kinds), anchor(omittedHeading))
}

func omittedTypes(os []estate.Omission) []string {
	out := make([]string, len(os))
	for i, x := range os {
		out[i] = x.Type
	}
	return out
}
