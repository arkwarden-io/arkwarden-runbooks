// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package verify

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// Facts checks what the facts file names against the code: its environments,
// the resource addresses, the procedure ids and the maintenance task ids. A name that matches nothing
// would otherwise be a fact no document shows. An address is matched whole,
// without an index, which is how the documents write it. A nil file is fine.
// tasks are the maintenance task ids there are (render.MaintenanceTasks).
func Facts(est *estate.Estate, f *facts.File, tasks []string) []Problem {
	if f == nil {
		return nil
	}
	var out []Problem
	add := func(line int, format string, args ...any) {
		out = append(out, Problem{File: facts.Name, Line: line, Message: fmt.Sprintf(format, args...)})
	}
	for name, e := range f.Environments {
		i := slices.IndexFunc(est.Environments, func(x estate.Environment) bool { return x.Name == name })
		if i < 0 {
			add(e.Line, "environment %q is not in the code (if a graph or inventory names it, give the same --graph and --inventory)", name)
			continue
		}
		known := map[string]bool{}
		for _, r := range est.Environments[i].Resources {
			known[r.Address] = true
		}
		for _, m := range est.Environments[i].Modules {
			known[m.Address] = true
		}
		address := func(line int, a string) {
			if !known[a] {
				add(line, "Terraform address %q is not in environment %q; write it as the catalogue does, without an index", a, name)
			}
		}
		for a, r := range e.Recovery {
			address(r.Line, a)
		}
		for _, c := range e.Critical {
			address(c.Line, c.Address)
		}
		for id := range e.Maintenance {
			if !slices.Contains(tasks, id) {
				add(e.Line, "environment %q: %q is not a maintenance task id", name, id)
			}
		}
		for id, p := range e.Procedures {
			if !slices.Contains(runbook.IDs(), id) {
				add(p.Line, "%q is not a procedure id", id)
			}
		}
	}
	slices.SortFunc(out, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Message, b.Message))
	})
	return out
}
