// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package controls

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// Control is one article or annex reference of a framework.
type Control struct {
	Framework string // NIS2, DORA, CRA or ISO27001
	ID        string // the article or annex reference, e.g. "Art. 21(2)(c)" or "A.8.13"
	Title     string
}

// RenderCoverage writes controls.md for env. coverage gives the resources each
// procedure covers, keyed by procedure id: the Resources of the runbooks
// runbook.Plan returned, so the runbook package alone decides what is
// covered. A procedure with no resources is left out. An unknown procedure id
// is an error.
func RenderCoverage(w io.Writer, env estate.Environment, coverage map[string][]string) error {
	for id := range coverage {
		if !slices.Contains(procedureIDs, id) {
			return fmt.Errorf("controls: unknown procedure id %q", id)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Control mapping: %s\n\n", md.Code(env.Name))
	b.WriteString("This page maps the runbooks and resources of this environment to the controls " +
		"they provide evidence for. It maps evidence; it is not a compliance assessment. " +
		"Whether a control is met depends on how the procedures are run and tested, on the " +
		"wider organisation and on the entity's own risk assessment, none of which this page can show.\n")

	wrote := false
	for _, fw := range frameworks {
		var section strings.Builder
		for _, en := range table {
			if en.Framework != fw.name {
				continue
			}
			var lines []string
			for _, p := range en.procedures {
				addrs := slices.Compact(slices.Sorted(slices.Values(coverage[p])))
				if len(addrs) == 0 {
					continue
				}
				lines = append(lines, procedureLine(p, addrs, len(env.Resources)))
			}
			if len(lines) == 0 {
				continue
			}
			fmt.Fprintf(&section, "\n### %s: %s\n\n%s\n", en.ID, en.Title, strings.Join(lines, "\n"))
		}
		if section.Len() == 0 {
			continue
		}
		wrote = true
		fmt.Fprintf(&b, "\n## %s\n", fw.title)
		if fw.note != "" {
			fmt.Fprintf(&b, "\n%s\n", fw.note)
		}
		b.WriteString(section.String())
	}
	if !wrote {
		b.WriteString("\nNo runbook of this environment maps to a control yet.\n")
	}
	writeCoverageNotes(&b, env)
	_, err := io.WriteString(w, b.String())
	return err
}

// writeCoverageNotes says which resource types have runbooks and lists the
// resources of this environment that hold state but have none, so the mapping
// above is not read as covering the whole estate.
func writeCoverageNotes(b *strings.Builder, env estate.Environment) {
	b.WriteString("\n## What the runbooks cover\n\n")
	b.WriteString("Runbooks exist for these resource types only. region-failover applies to a type of db-restore, storage-restore, secret-rotate, key-rotate, cert-renew or service-scale that has resources in two or more regions. state-recover applies to every root module.\n\n")
	covered := runbook.CoveredTypes()
	for _, id := range procedureIDs {
		types := covered[id]
		if len(types) == 0 {
			continue
		}
		quoted := make([]string, len(types))
		for i, t := range types {
			quoted[i] = md.Code(t)
		}
		fmt.Fprintf(b, "- %s: %s\n", md.Code(id), strings.Join(quoted, ", "))
	}
	uncovered := runbook.UncoveredIn(env)
	if len(uncovered) == 0 {
		return
	}
	b.WriteString("\nThese resources of this environment hold data or state but have no runbook, so nothing above speaks to their backup or recovery:\n\n")
	for _, u := range uncovered {
		quoted := make([]string, len(u.Addresses))
		for i, a := range u.Addresses {
			quoted[i] = md.Code(a)
		}
		fmt.Fprintf(b, "- %s: %s\n", md.Code(u.Type), strings.Join(quoted, ", "))
	}
}

func procedureLine(id string, addrs []string, total int) string {
	link := fmt.Sprintf("- [%s](runbooks/%s.md): ", md.Code(id), id)
	if (id == findingRespond || id == stateRecover) && len(addrs) == total {
		return fmt.Sprintf("%severy resource of the environment (%d)", link, total)
	}
	quoted := make([]string, len(addrs))
	for i, a := range addrs {
		quoted[i] = md.Code(a)
	}
	return link + strings.Join(quoted, ", ")
}
