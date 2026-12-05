// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package controls

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// Control is one article or annex reference of a framework.
type Control struct {
	Framework string // NIS2, DORA, CRA or ISO27001
	ID        string // the article or annex reference, e.g. "Art. 21(2)(c)" or "A.8.13"
	Title     string
}

// For returns the controls a procedure gives evidence for, ordered by
// framework (NIS2, DORA, CRA, ISO27001) and then by id. An unknown procedure id
// gives nil.
func For(procedureID string) []Control {
	var out []Control
	for _, en := range table {
		if slices.Contains(en.procedures, procedureID) {
			out = append(out, en.Control)
		}
	}
	return out
}

// Covers returns the addresses of the resources in env that procedureID
// applies to, sorted. It mirrors when the runbook package emits the
// procedure: by resource type, for region-failover the types present in two or
// more regions, and for finding-respond every resource.
func Covers(procedureID string, env estate.Environment) []string {
	var out []string
	switch procedureID {
	case findingRespond:
		for _, r := range env.Resources {
			out = append(out, r.Address)
		}
	case regionFailover:
		regions := map[string]map[string]bool{}
		for _, r := range env.Resources {
			if r.Region == "" {
				continue
			}
			if regions[r.Type] == nil {
				regions[r.Type] = map[string]bool{}
			}
			regions[r.Type][r.Region] = true
		}
		for _, r := range env.Resources {
			if len(regions[r.Type]) >= 2 {
				out = append(out, r.Address)
			}
		}
	default:
		types := resourceTypes[procedureID]
		for _, r := range env.Resources {
			if slices.Contains(types, r.Type) {
				out = append(out, r.Address)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Render writes controls.md for env, covering the procedures in ids.
// The resources named for each procedure are those Covers finds. A procedure
// with no resource in env is left out. An unknown procedure id is an error.
func Render(w io.Writer, env estate.Environment, ids []string) error {
	coverage := map[string][]string{}
	for _, id := range ids {
		if !slices.Contains(procedureIDs, id) {
			return fmt.Errorf("controls: unknown procedure id %q", id)
		}
		coverage[id] = Covers(id, env)
	}
	return RenderCoverage(w, env, coverage)
}

// RenderCoverage is Render with the resources each procedure covers given by
// the caller, keyed by procedure id (for example from the runbooks'
// Resources). A procedure with no resources is left out.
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
	_, err := io.WriteString(w, b.String())
	return err
}

func procedureLine(id string, addrs []string, total int) string {
	link := fmt.Sprintf("- [%s](runbooks/%s.md): ", md.Code(id), id)
	if id == findingRespond && len(addrs) == total {
		return fmt.Sprintf("%severy resource of the environment (%d)", link, total)
	}
	quoted := make([]string, len(addrs))
	for i, a := range addrs {
		quoted[i] = md.Code(a)
	}
	return link + strings.Join(quoted, ", ")
}

// naturalLess orders ids such as "A.5.30" before "A.8.6" and "Art. 9(4)(c)"
// before "Art. 11": runs of digits compare as numbers.
func naturalLess(a, b string) bool {
	for a != "" && b != "" {
		da, db := unicode.IsDigit(rune(a[0])), unicode.IsDigit(rune(b[0]))
		if da && db {
			na, ra := leadingRun(a, true)
			nb, rb := leadingRun(b, true)
			if len(na) != len(nb) { // no leading zeros in ids, so length orders numbers
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			a, b = ra, rb
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func leadingRun(s string, digits bool) (run, rest string) {
	i := 0
	for i < len(s) && unicode.IsDigit(rune(s[i])) == digits {
		i++
	}
	return s[:i], s[i:]
}
