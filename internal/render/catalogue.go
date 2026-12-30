// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

const omittedHeading = "Not brought into code"

// Catalogue writes the resource catalogue of one environment as Markdown: one
// table per service area listing every resource with its name, the line that
// declares it and its references, then what was renamed or moved, what other
// teams manage, what has no owner and what Import left out of code and why.
func Catalogue(w io.Writer, _ *estate.Estate, env estate.Environment) error {
	var b strings.Builder
	rs := sortedResources(env)
	moved, theirs, unclear := renamed(rs), others(env, estate.HeldTeam), others(env, estate.HeldUnclear)
	by, areas := groupByArea(rs)
	fmt.Fprintf(&b, "# Resource catalogue: %s\n\n", md.Code(env.Name))
	if len(rs) == 0 {
		fmt.Fprintf(&b, "%s declares no resources in code.\n\n", md.Code(env.Name))
	} else {
		fmt.Fprintf(&b, "%s in code, in %s. The name is the one in the cloud where the import knows it, else the one in code. The file column links to the line that declares each resource.\n\n",
			plural(len(rs), "resource"), plural(len(areas), "service area"))
		for _, a := range areas {
			fmt.Fprintf(&b, "- [%s](#%s): %d\n", a, anchor(a), len(by[a]))
		}
		for _, x := range []struct {
			heading string
			n       int
		}{{renamedHeading, len(moved)}, {otherTeamsHeading, len(theirs)}, {unclearHeading, len(unclear)}} {
			if x.n > 0 {
				fmt.Fprintf(&b, "- [%s](#%s): %d\n", x.heading, anchor(x.heading), x.n)
			}
		}
		b.WriteString("\n")
		// With several root modules, the address alone does not say where a
		// command runs.
		severalRoots := slices.ContainsFunc(rs, func(r estate.Resource) bool { return normRoot(r.Root) != normRoot(rs[0].Root) })
		for _, a := range areas {
			writeAreaTable(&b, a, by[a], severalRoots)
			references(&b, by[a], env.Edges)
		}
	}
	writeRenamed(&b, moved)
	writeOthers(&b, otherTeamsHeading, "Other teams manage these. Ask the team before touching one. No runbook is written for them.",
		"Team", theirs, func(o estate.Other) string { return teamCell(o.Team, env.Facts.TeamContact(o.Team)) })
	writeOthers(&b, unclearHeading, "Nobody has claimed these. Decide who owns one before changing it. Runbooks cover only the ones this code declares.",
		"Likely team", unclear, func(o estate.Other) string { return teamCell(o.Hint, env.Facts.TeamContact(o.Hint)) })
	writeOmittedTable(&b, env.Omitted)
	_, err := io.WriteString(w, b.String())
	return err
}

func writeAreaTable(b *strings.Builder, area string, rs []estate.Resource, showRoot bool) {
	fmt.Fprintf(b, "## %s\n\n", area)
	root, head, rule := "", "", ""
	if showRoot {
		head, rule = " Root |", " --- |"
	}
	b.WriteString("| Address |" + head + " Name | Type | Declared in | Account | Region | Owner |\n| --- |" + rule + " --- | --- | --- | --- | --- | --- |\n")
	for _, r := range rs {
		if showRoot {
			root = " " + md.CellCode(normRoot(r.Root)) + " |"
		}
		fmt.Fprintf(b, "| %s |%s %s | %s | %s | %s | %s | %s |\n",
			md.CellCode(r.Address), root, nameCell(r), md.CellCode(r.Type), fileLink(r.File, r.Line),
			md.Text(dash(r.Account)), md.Text(dash(r.Region)), ownerCell(r))
	}
	b.WriteString("\n")
}

// ownerTags lists the tags that say who owns a resource. A tag value is set by
// whoever can tag the resource in the cloud account, so each one is a code
// span: plain text would let a value that holds https:// or www. become a link.
func ownerTags(tags map[string]string) string {
	var out []string
	for k, v := range tags {
		l := strings.ToLower(k)
		if strings.Contains(l, "owner") || l == "team" || strings.Contains(l, "contact") {
			// The key is judged too: it can hold a credential itself, or say
			// that a short value is one, as in owner_password.
			switch {
			case facts.LooksLikeCredential(k):
				out = append(out, withheld)
				continue
			case facts.LooksLikeCredential(v), facts.LooksLikeCredential(k + "=" + v):
				out = append(out, md.CellCode(k+"=")+withheld)
				continue
			}
			out = append(out, md.CellCode(k+"="+v))
		}
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

func writeOmittedTable(b *strings.Builder, om []estate.Omission) {
	fmt.Fprintf(b, "## %s\n\n", omittedHeading)
	if len(om) == 0 {
		b.WriteString("Nothing is recorded as left out of code.\n")
		return
	}
	om = append([]estate.Omission{}, om...)
	sort.SliceStable(om, func(i, j int) bool {
		a, c := om[i], om[j]
		if a.Type != c.Type {
			return a.Type < c.Type
		}
		if a.ID != c.ID {
			return a.ID < c.ID
		}
		if a.Reason != c.Reason {
			return a.Reason < c.Reason
		}
		return a.Account < c.Account
	})
	fmt.Fprintf(b, "%s found by ArkWarden Import and left out of code:\n\n", plural(len(om), "resource"))
	b.WriteString("| Type | ID | Account | Reason |\n| --- | --- | --- | --- |\n")
	for _, x := range om {
		fmt.Fprintf(b, "| %s | %s | %s | %s |\n", md.CellCode(x.Type), md.CellCode(dash(x.ID)), md.Text(dash(x.Account)), md.Text(dash(x.Reason)))
	}
}
