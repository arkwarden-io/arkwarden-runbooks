// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// HandbookOptions is what the handbook pages of an environment depend on,
// beside the code.
type HandbookOptions struct {
	Runbooks []runbook.Runbook // the environment's procedures, from runbook.Plan
	Written  bool              // whether they are written, and so can be linked
	// Intervals replaces the default interval of maintenance tasks, by task id.
	Intervals map[string]string
}

// Handbook returns the handbook pages of one environment by file name:
// delivery.md, access.md, monitoring.md, network.md and maintenance.md. A page
// with nothing to say is left out.
func Handbook(env estate.Environment, hb *input.Handbook, o HandbookOptions) map[string][]byte {
	h := newHandbook(env, hb, o)
	out := map[string][]byte{}
	for name, body := range map[string]string{
		"delivery.md":    h.delivery(),
		"access.md":      h.access(),
		"monitoring.md":  h.monitoring(),
		"network.md":     h.network(),
		"maintenance.md": h.maintenance(),
	} {
		if body != "" {
			out[name] = []byte(strings.TrimRight(body, "\n") + "\n")
		}
	}
	return out
}

type handbook struct {
	env   estate.Environment
	hb    *input.Handbook
	o     HandbookOptions
	rs    []estate.Resource
	known map[string]bool // the environment's resource and module addresses
}

func newHandbook(env estate.Environment, hb *input.Handbook, o HandbookOptions) *handbook {
	h := &handbook{env: env, hb: hb, o: o, rs: sortedResources(env), known: map[string]bool{}}
	for _, r := range env.Resources {
		h.known[r.Address] = true
	}
	for _, m := range env.Modules {
		h.known[m.Address] = true
	}
	return h
}

// roots are the environment's root modules that were read.
func (h *handbook) roots() []*input.Root {
	var out []*input.Root
	for _, dir := range h.env.Roots {
		if dir == "" {
			dir = "."
		}
		if r := h.hb.Roots[dir]; r != nil {
			out = append(out, r)
		}
	}
	return out
}

// referrers are the addresses of this environment that refer to r.
func (h *handbook) referrers(r estate.Resource) []string {
	root := h.hb.Roots[normRoot(r.Root)]
	if root == nil {
		return nil
	}
	var out []string
	for _, a := range root.Referrers[r.Address] {
		if h.known[a] {
			out = append(out, a)
		}
	}
	return out
}

func (h *handbook) ofTypes(types ...string) []estate.Resource {
	var out []estate.Resource
	for _, r := range h.rs {
		if slices.Contains(types, r.Type) {
			out = append(out, r)
		}
	}
	return out
}

// procedure is the cell that names the procedures covering an address.
func (h *handbook) procedure(address string, ids ...string) string {
	var out []string
	for _, rb := range h.o.Runbooks {
		if slices.Contains(ids, rb.ID) && slices.Contains(rb.Resources, address) {
			out = append(out, h.runbookRef(rb.ID))
		}
	}
	return dash(strings.Join(out, ", "))
}

// runbookRef links a procedure when it is written, and only names it when not.
func (h *handbook) runbookRef(id string) string {
	if h.o.Written {
		return fmt.Sprintf("[%s](runbooks/%s.md)", md.Code(id), id)
	}
	return md.Code(id)
}

// resourceTable writes a register: each resource with what refers to it and,
// when procedures are given, the one that rotates or renews it.
func (h *handbook) resourceTable(b *strings.Builder, rs []estate.Resource, procedures ...string) {
	b.WriteString("| Address | Type | Declared in | Referred to by |")
	sep := "\n| --- | --- | --- | --- |"
	if len(procedures) > 0 {
		b.WriteString(" Procedure |")
		sep += " --- |"
	}
	b.WriteString(sep + "\n")
	for _, r := range rs {
		refs := dash(joinList(cellCodes(h.referrers(r))))
		fmt.Fprintf(b, "| %s | %s | %s | %s |", md.CellCode(r.Address), md.CellCode(r.Type), fileLink(r.File, r.Line), refs)
		if len(procedures) > 0 {
			fmt.Fprintf(b, " %s |", h.procedure(r.Address, procedures...))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
}

func cellCodes(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = md.CellCode(s)
	}
	return out
}

// command is one command template to print for the resources it is about.
type command struct {
	types []string // the resource types that call for it
	tpl   string
}

// commandsFor fills the templates for the resources they are about, once per
// distinct line.
func commandsFor(rs []estate.Resource, list []command) []string {
	var out []string
	for _, c := range list {
		var lines []string
		for _, r := range rs {
			if !slices.Contains(c.types, r.Type) {
				continue
			}
			if line := runbook.Fill(c.tpl, r); !slices.Contains(lines, line) {
				lines = append(lines, line)
			}
		}
		slices.Sort(lines)
		for _, l := range lines {
			if !slices.Contains(out, l) {
				out = append(out, l)
			}
		}
	}
	return out
}

func shellBlock(b *strings.Builder, lines []string) {
	if len(lines) == 0 {
		return
	}
	text := strings.Join(lines, "\n")
	fence := md.Fence(text)
	fmt.Fprintf(b, "%ssh\n%s\n%s\n\n", fence, text, fence)
}

// withValues appends the table of the placeholders the page's commands hold.
func withValues(page string) string {
	var used []string
	inShell := false
	for _, line := range strings.Split(page, "\n") {
		switch {
		case strings.HasPrefix(line, "```"):
			inShell = !inShell
		case inShell:
			used = append(used, runbook.PlaceholdersIn(line)...)
		}
	}
	slices.Sort(used)
	used = slices.Compact(used)
	if len(used) == 0 {
		return page
	}
	var b strings.Builder
	b.WriteString(strings.TrimRight(page, "\n"))
	b.WriteString("\n\n## Values to fill in\n\n| Placeholder | Meaning |\n| --- | --- |\n")
	for _, p := range used {
		fmt.Fprintf(&b, "| %s | %s |\n", md.Code(p), runbook.Placeholders[p])
	}
	return b.String()
}

const maxFreeRunes = 200

var credentialRE = regexp.MustCompile(`AKIA[0-9A-Z]{16}|-----BEGIN|gh[pousr]_[A-Za-z0-9]{20}|` +
	`(?i:(password|passwd|secret|token|api[_-]?key)\s*[:=]\s*[^\s<{$]{6})|://[^/\s:@]+:[^/\s@]+@`)

// free writes text a person wrote (a description, a name from a pipeline file)
// so that it stays one piece of plain text: no code span, link or bare URL,
// and nothing verify would read as one. Something that looks like a credential
// is not written at all.
func free(s string) string {
	s = md.OneLine(s)
	if credentialRE.MatchString(s) {
		return "(not shown: it looks like it holds a credential)"
	}
	if r := []rune(s); len(r) > maxFreeRunes {
		s = string(r[:maxFreeRunes]) + "..."
	}
	s = strings.NewReplacer("`", "'", "](", "] (").Replace(s)
	return strings.NewReplacer("://", ":&#47;&#47;", "www.", "www&#46;").Replace(md.Text(s))
}
