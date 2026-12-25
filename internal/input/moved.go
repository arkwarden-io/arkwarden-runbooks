// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"maps"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// locate finds a resource's graph node, at its address or, for a graph older
// than a moved block, at an earlier one.
func (gi *graphIndex) locate(r *estate.Resource, root string, single bool) (graphNode, bool) {
	n, ok := gi.lookup(r.Address, root, single)
	for i := 0; !ok && i < len(r.Earlier); i++ {
		if n, ok = gi.lookup(r.Earlier[i], root, single); ok {
			r.Names.GraphAt = r.Earlier[i]
		}
	}
	return n, ok
}

// moveDecl is one moved block, as addresses of its own module without instance
// keys.
type moveDecl struct{ From, To string }

// maxEarlier bounds the addresses followed for one resource.
const maxEarlier = 100

// moveAddress is a moved block's from or to without instance keys, or "".
func moveAddress(e hcl.Expression) string {
	if e == nil {
		return ""
	}
	tr, diags := hcl.AbsTraversalForExpr(e)
	if diags.HasErrors() {
		return ""
	}
	var parts []string
	for _, step := range tr {
		switch t := step.(type) {
		case hcl.TraverseRoot:
			parts = append(parts, t.Name)
		case hcl.TraverseAttr:
			parts = append(parts, t.Name)
		}
	}
	a := strings.Join(parts, ".")
	if !addressRE.MatchString(a) {
		return ""
	}
	return a
}

func (c *dirConfig) addMove(from, to hcl.Expression) {
	m := moveDecl{moveAddress(from), moveAddress(to)}
	if m.From != "" && m.To != "" && m.From != m.To {
		c.Moves = append(c.Moves, m)
	}
}

// earlier follows moved blocks backwards from addr, chains and module moves
// included, and returns the addresses it had before, sorted. current are the
// addresses declared now, which are nobody's earlier address.
func earlier(addr string, moves []moveDecl, current map[string]bool) []string {
	seen := map[string]bool{addr: true}
	queue := []string{addr}
	for len(queue) > 0 && len(seen) <= maxEarlier {
		x := queue[0]
		queue = queue[1:]
		for _, m := range moves {
			var prev string
			switch {
			case x == m.To:
				prev = m.From
			case strings.HasPrefix(m.To, "module.") && strings.HasPrefix(x, m.To+"."):
				prev = m.From + x[len(m.To):]
			default:
				continue
			}
			if !seen[prev] {
				seen[prev] = true
				queue = append(queue, prev)
			}
		}
	}
	delete(seen, addr)
	maps.DeleteFunc(seen, func(a string, _ bool) bool { return current[a] })
	return slices.Sorted(maps.Keys(seen))
}
