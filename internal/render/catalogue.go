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

const omittedHeading = "Not brought into code"

// Catalogue writes the resource catalogue of one environment as Markdown: one
// table per service area listing every resource with the line that declares
// it, then the resources Import left out of code and why.
func Catalogue(w io.Writer, _ *estate.Estate, env estate.Environment) error {
	var b strings.Builder
	rs := sortedResources(env)
	by, areas := groupByArea(rs)
	fmt.Fprintf(&b, "# Resource catalogue: %s\n\n", md.Code(env.Name))
	if len(rs) == 0 {
		fmt.Fprintf(&b, "%s declares no resources in code.\n\n", md.Code(env.Name))
	} else {
		fmt.Fprintf(&b, "%s in code, in %s. The file column links to the line that declares each resource.\n\n",
			plural(len(rs), "resource"), plural(len(areas), "service area"))
		for _, a := range areas {
			fmt.Fprintf(&b, "- [%s](#%s): %d\n", a, anchor(a), len(by[a]))
		}
		b.WriteString("\n")
		for _, a := range areas {
			writeAreaTable(&b, a, by[a])
		}
	}
	writeOmittedTable(&b, env.Omitted)
	_, err := io.WriteString(w, b.String())
	return err
}

func writeAreaTable(b *strings.Builder, area string, rs []estate.Resource) {
	fmt.Fprintf(b, "## %s\n\n", area)
	b.WriteString("| Address | Type | Declared in | Module | Account | Region | Owner |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, r := range rs {
		module := "-"
		if r.Module != "" {
			module = md.CellCode(r.Module)
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %s |\n",
			md.CellCode(r.Address), md.CellCode(r.Type), fileLink(r.File, r.Line), module,
			md.Text(dash(r.Account)), md.Text(dash(r.Region)), dash(ownerTags(r.Tags)))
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
