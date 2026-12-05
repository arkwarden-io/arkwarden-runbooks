// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// maxNodes caps the boxes in the diagram; smaller groups are folded into one.
const maxNodes = 20

const foldedKey = "~folded"

// node is one box of the diagram: a module call, or the resources a root
// declares directly in one service area.
type node struct {
	key       string
	module    bool
	area      string
	root      string
	resources int
	groups    int  // only for the folded node
	showRoot  bool // the environment has several roots, so name it
}

// display names the node in prose.
func (n node) display() string {
	switch {
	case n.key == foldedKey:
		return "the folded groups"
	case n.module:
		return md.Code(n.key)
	}
	if !n.showRoot {
		return fmt.Sprintf("the %s resources", n.area)
	}
	return fmt.Sprintf("the %s resources in %s", n.area, rootRef(n.root))
}

func (n node) label() string {
	count := plural(n.resources, "resource")
	switch {
	case n.key == foldedKey:
		return plural(n.groups, "other group") + "<br/>" + count
	case n.module:
		return n.key + "<br/>" + count
	case !n.showRoot:
		return n.area + "<br/>" + count
	}
	return n.area + "<br/>" + n.root + " · " + count
}

type link struct{ from, to string }

// graph is the grouped view of an environment: nodes and the references
// between them.
type graph struct {
	nodes   map[string]*node
	edges   []link
	modules []string // module addresses, longest first, for prefix lookup
	byAddr  map[string]string
}

var indexRe = regexp.MustCompile(`\[[^\]]*\]`)

func buildGraph(env estate.Environment, rs []estate.Resource) *graph {
	g := &graph{nodes: map[string]*node{}, byAddr: map[string]string{}}
	for _, m := range env.Modules {
		g.nodes[m.Address] = &node{key: m.Address, module: true, root: normRoot(m.Root)}
		g.modules = append(g.modules, m.Address)
	}
	for _, r := range rs {
		key := r.Module
		if key == "" {
			area := areaOf(r.Type)
			key = "root|" + normRoot(r.Root) + "|" + area
			if g.nodes[key] == nil {
				g.nodes[key] = &node{key: key, area: area, root: normRoot(r.Root)}
			}
		} else if g.nodes[key] == nil {
			g.nodes[key] = &node{key: key, module: true, root: normRoot(r.Root)}
			g.modules = append(g.modules, key)
		}
		g.nodes[key].resources++
		g.byAddr[r.Address] = key
	}
	sort.Slice(g.modules, func(i, j int) bool {
		if len(g.modules[i]) != len(g.modules[j]) {
			return len(g.modules[i]) > len(g.modules[j])
		}
		return g.modules[i] < g.modules[j]
	})
	roots := map[string]bool{}
	for _, n := range g.nodes {
		roots[n.root] = true
	}
	for _, n := range g.nodes {
		n.showRoot = len(roots) > 1
	}
	g.edges = g.groupEdges(env.Edges)
	return g
}

// resolve maps a referenced address to the node that holds it, or "".
func (g *graph) resolve(addr string) string {
	addr = indexRe.ReplaceAllString(addr, "")
	if k, ok := g.byAddr[addr]; ok {
		return k
	}
	for _, m := range g.modules {
		if addr == m || strings.HasPrefix(addr, m+".") {
			return m
		}
	}
	return ""
}

// groupEdges lifts resource-level references to node-level links: no
// self-links, no duplicates, sorted.
func (g *graph) groupEdges(edges []estate.Edge) []link {
	seen := map[link]bool{}
	var out []link
	for _, e := range edges {
		from, to := g.resolve(e.From), g.resolve(e.To)
		l := link{from, to}
		if from == "" || to == "" || from == to || seen[l] {
			continue
		}
		seen[l] = true
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].from != out[j].from {
			return out[i].from < out[j].from
		}
		return out[i].to < out[j].to
	})
	return out
}

// folded is what fold left out of the picture.
type folded struct {
	groups, resources int
}

// fold keeps the maxNodes largest nodes and merges the rest into one node.
func (g *graph) fold() (nodes []*node, edges []link, f folded) {
	all := make([]*node, 0, len(g.nodes))
	for _, n := range g.nodes {
		all = append(all, n)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].resources != all[j].resources {
			return all[i].resources > all[j].resources
		}
		return all[i].key < all[j].key
	})
	keep := map[string]bool{}
	if len(all) <= maxNodes {
		for _, n := range all {
			keep[n.key] = true
		}
		nodes = all
	} else {
		nodes = append(nodes, all[:maxNodes-1]...)
		for _, n := range all[:maxNodes-1] {
			keep[n.key] = true
		}
		for _, n := range all[maxNodes-1:] {
			f.groups++
			f.resources += n.resources
		}
		nodes = append(nodes, &node{key: foldedKey, resources: f.resources, groups: f.groups})
		keep[foldedKey] = true
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].key < nodes[j].key })

	remap := func(k string) string {
		if keep[k] {
			return k
		}
		return foldedKey
	}
	seen := map[link]bool{}
	for _, l := range g.edges {
		m := link{remap(l.from), remap(l.to)}
		if m.from == m.to || seen[m] {
			continue
		}
		seen[m] = true
		edges = append(edges, m)
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].from != edges[j].from {
			return edges[i].from < edges[j].from
		}
		return edges[i].to < edges[j].to
	})
	return nodes, edges, f
}

var mermaidEscaper = strings.NewReplacer(`"`, "#quot;", "<", "#lt;", ">", "#gt;", "`", "'")

// mermaidLabel escapes a label but keeps its <br/> line breaks.
func mermaidLabel(s string) string {
	parts := strings.Split(strings.ReplaceAll(s, "\n", " "), "<br/>")
	for i, p := range parts {
		parts[i] = mermaidEscaper.Replace(p)
	}
	return strings.Join(parts, "<br/>")
}

// writeMermaid writes the flowchart; roots get a subgraph each when the
// environment has more than one.
func writeMermaid(b *strings.Builder, nodes []*node, edges []link) {
	id := map[string]string{}
	for i, n := range nodes {
		id[n.key] = fmt.Sprintf("n%d", i+1)
	}
	roots := map[string][]*node{}
	var rootNames []string
	for _, n := range nodes {
		if n.key == foldedKey {
			continue
		}
		if _, ok := roots[n.root]; !ok {
			rootNames = append(rootNames, n.root)
		}
		roots[n.root] = append(roots[n.root], n)
	}
	sort.Strings(rootNames)
	b.WriteString("```mermaid\nflowchart LR\n")
	line := func(indent string, n *node) {
		open, shut := "[", "]"
		if !n.module {
			open, shut = "([", "])"
		}
		fmt.Fprintf(b, "%s%s%s\"%s\"%s\n", indent, id[n.key], open, mermaidLabel(n.label()), shut)
	}
	multi := len(rootNames) > 1
	for i, r := range rootNames {
		indent := "  "
		if multi {
			title := r
			if normRoot(r) == "." {
				title = "repository root"
			}
			fmt.Fprintf(b, "  subgraph r%d[\"%s\"]\n", i+1, mermaidLabel(title))
			indent = "    "
		}
		for _, n := range roots[r] {
			line(indent, n)
		}
		if multi {
			b.WriteString("  end\n")
		}
	}
	for _, n := range nodes {
		if n.key == foldedKey {
			line("  ", n)
		}
	}
	for _, l := range edges {
		fmt.Fprintf(b, "  %s --> %s\n", id[l.from], id[l.to])
	}
	b.WriteString("```\n")
}
