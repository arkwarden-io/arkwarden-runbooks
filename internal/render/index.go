// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// IndexInput is what the run knows beyond the environment itself.
type IndexInput struct {
	// Documents are the other documents the run writes for the environment.
	Documents []Document
	// Stateful are the addresses that should have recovery targets.
	Stateful []string
	// Procedures are the runbooks the run writes.
	Procedures []IndexProcedure
}

// Document is one document of the environment.
type Document struct {
	Path  string // relative to the environment's directory
	Title string // as Markdown
}

// IndexProcedure is one runbook and the resources it is about.
type IndexProcedure struct {
	ID        string
	Resources []string
}

// Index writes index.md, the page to start from: what the environment is for,
// who to reach, the documents about it and what the facts file leaves out.
func Index(w io.Writer, env estate.Environment, in IndexInput) error {
	f := env.Facts
	if f == nil {
		f = &facts.Environment{}
	}
	x := &index{f: f}
	fmt.Fprintf(&x.b, "# Start here: %s\n\n", md.Code(env.Name))
	fmt.Fprintf(&x.b, "Purpose: %s\n", x.value("Purpose", f.Purpose))
	x.documents(in.Documents)
	x.ownership()
	x.critical()
	x.recovery(in.Stateful)
	x.vendors()
	x.tests(in.Procedures)
	x.notRecorded()
	_, err := io.WriteString(w, x.b.String())
	return err
}

type index struct {
	f       *facts.Environment
	b       strings.Builder
	missing []string
}

func (x *index) miss(what string) string {
	x.missing = append(x.missing, what)
	return facts.NotRecorded
}

// value is a fact as plain text, counted when it is missing.
func (x *index) value(what, v string) string {
	if v == "" {
		return x.miss(what)
	}
	return md.Text(v)
}

func (x *index) people(what string, cs []facts.Contact) {
	if len(cs) == 0 {
		fmt.Fprintf(&x.b, "- %s: %s\n", what, x.miss(what))
		return
	}
	fmt.Fprintf(&x.b, "- %s:\n", what)
	for _, c := range cs {
		text := md.Text(c.Name)
		if c.Contact != "" {
			if text != "" {
				text += ": "
			}
			text += md.Text(c.Contact)
		}
		fmt.Fprintf(&x.b, "  - %s\n", text)
	}
}

func (x *index) documents(docs []Document) {
	x.b.WriteString("\n## Documents\n\n")
	runbooks := false
	for _, d := range docs {
		indent := ""
		if strings.HasPrefix(d.Path, "runbooks/") {
			if !runbooks {
				x.b.WriteString("- Runbooks\n")
				runbooks = true
			}
			indent = "  "
		}
		fmt.Fprintf(&x.b, "%s- [%s](%s)\n", indent, d.Title, d.Path)
	}
	if !runbooks {
		return
	}
	// Said here, where the runbooks are listed, so a missing one is not read as
	// a resource that needs none.
	types := "`--controls` writes the list of those types."
	if slices.ContainsFunc(docs, func(d Document) bool { return d.Path == "controls.md" }) {
		types = "[What the runbooks cover](controls.md#what-the-runbooks-cover) lists those types."
	}
	x.b.WriteString("\nRunbooks are written for some resource types only: a resource with none is still in the [resource catalogue](catalogue.md). " + types + "\n")
}

func (x *index) ownership() {
	x.b.WriteString("\n## Ownership and support\n\n")
	fmt.Fprintf(&x.b, "- Owner: %s\n", x.value("Owner", x.f.Owner))
	x.people("Escalation", x.f.Escalation)
	fmt.Fprintf(&x.b, "- Support hours: %s\n", x.value("Support hours", x.f.SupportHours))
	fmt.Fprintf(&x.b, "- Last review: %s\n", x.value("Last review of these documents", x.f.Review.Last))
	fmt.Fprintf(&x.b, "- Review every: %s\n", x.value("How often to review these documents", x.f.Review.Every))
	fmt.Fprintf(&x.b, "- Access requests: %s\n", x.value("How to request access", x.f.Access.Request))
	x.people("Emergency access accounts", x.f.Access.Emergency)
	fmt.Fprintf(&x.b, "- Decision records: %s\n", x.value("Decision records", x.f.Decisions))
}

func (x *index) critical() {
	x.b.WriteString("\n## Critical resources\n\n")
	if len(x.f.Critical) == 0 {
		x.b.WriteString(x.miss("Critical resources") + "\n")
		return
	}
	for _, c := range x.f.Critical {
		fmt.Fprintf(&x.b, "- %s\n", md.Code(c.Address))
	}
}

// recovery lists the targets of every resource that holds data, is called
// critical or has a target in the file.
func (x *index) recovery(stateful []string) {
	addresses := append([]string{}, stateful...)
	for _, c := range x.f.Critical {
		addresses = append(addresses, c.Address)
	}
	for a := range x.f.Recovery {
		addresses = append(addresses, a)
	}
	slices.Sort(addresses)
	addresses = slices.Compact(addresses)
	if len(addresses) == 0 {
		return
	}
	x.b.WriteString("\n## Recovery targets\n\n| Resource | RTO | RPO | Last tested | Result |\n| --- | --- | --- | --- | --- |\n")
	for _, a := range addresses {
		r := x.f.Recovery[a]
		var absent []string
		cell := func(what, v string) string {
			if v == "" {
				absent = append(absent, what)
				return facts.NotRecorded
			}
			return md.Text(v)
		}
		fmt.Fprintf(&x.b, "| %s | %s | %s | %s | %s |\n", md.CellCode(a),
			cell("RTO", r.RTO), cell("RPO", r.RPO), cell("last test", r.LastTest), cell("test result", r.Result))
		if len(absent) > 0 {
			x.miss(fmt.Sprintf("Recovery of %s: %s", md.Code(a), strings.Join(absent, ", ")))
		}
	}
}

func (x *index) vendors() {
	x.b.WriteString("\n## Vendors\n\n")
	if len(x.f.Vendors) == 0 {
		x.b.WriteString(x.miss("Vendors") + "\n")
		return
	}
	x.b.WriteString("| Vendor | Support | Renews |\n| --- | --- | --- |\n")
	cell := func(v string) string {
		if v == "" {
			return facts.NotRecorded
		}
		return md.Text(v)
	}
	for _, v := range x.f.Vendors {
		fmt.Fprintf(&x.b, "| %s | %s | %s |\n", cell(v.Name), cell(v.Support), cell(v.Renews))
	}
}

// tests counts the procedures with no recorded test, of their own or of one of
// their resources.
func (x *index) tests(ps []IndexProcedure) {
	for _, p := range ps {
		tested := x.f.Procedures[p.ID].LastTest != "" ||
			slices.ContainsFunc(p.Resources, func(a string) bool { return x.f.Recovery[a].LastTest != "" })
		if !tested {
			x.miss(fmt.Sprintf("Last test of the %s procedure", md.Code(p.ID)))
		}
	}
}

func (x *index) notRecorded() {
	x.b.WriteString("\n## Not recorded\n\n")
	if len(x.missing) == 0 {
		x.b.WriteString("Nothing: every fact these documents ask for is in " + md.Code(facts.Name) + ".\n")
		return
	}
	verb := "facts are"
	if len(x.missing) == 1 {
		verb = "fact is"
	}
	fmt.Fprintf(&x.b, "%d %s not recorded. Add them to %s at the root of the repository (%s writes a first one).\n\n",
		len(x.missing), verb, md.Code(facts.Name), md.Code("arkwarden-runbooks init"))
	for _, m := range x.missing {
		fmt.Fprintf(&x.b, "- %s\n", m)
	}
}
