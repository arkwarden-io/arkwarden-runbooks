// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// Prose writes extra text for a runbook's steps. Expand returns it by step
// index (into Runbook.Steps). A nil Prose means the templates alone.
type Prose interface {
	Expand(ctx context.Context, rb Runbook) (map[int]string, error)
}

// ModelNoteMarker is the line that introduces a note a model wrote, so a reader
// knows which text of a runbook is the template's and which is the model's.
const ModelNoteMarker = "*Model-written note:*"

// Render writes rb as Markdown. It is RenderContext with context.Background.
func Render(w io.Writer, rb Runbook, prose Prose) error {
	return RenderContext(context.Background(), w, rb, prose)
}

// RenderContext writes rb as Markdown. The context is passed to prose, which
// may call a model; with a nil prose it is unused.
func RenderContext(ctx context.Context, w io.Writer, rb Runbook, prose Prose) error {
	var extra map[int]string
	if prose != nil {
		var err error
		if extra, err = prose.Expand(ctx, rb); err != nil {
			return fmt.Errorf("runbook %s: prose: %w", rb.ID, err)
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", rb.Title)
	if p, ok := procedureByID(rb.ID); ok && p.summary != "" {
		fmt.Fprintf(&b, "%s\n\n", p.summary)
	}
	b.WriteString("Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.\n\n")

	b.WriteString("## Resources\n\n")
	for _, a := range rb.Resources {
		fmt.Fprintf(&b, "- %s\n", md.Code(a))
	}
	b.WriteString("\n")

	if ph := placeholdersOf(rb); len(ph) > 0 {
		b.WriteString("## Values to fill in\n\n| Placeholder | Meaning |\n| --- | --- |\n")
		for _, p := range ph {
			meaning, ok := Placeholders[p]
			if !ok {
				meaning = "Fill in the value."
			}
			fmt.Fprintf(&b, "| %s | %s |\n", md.Code(p), meaning)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Steps\n\n")
	for i, s := range rb.Steps {
		lead := fmt.Sprintf("%d. ", i+1)
		pad := strings.Repeat(" ", len(lead))
		text := placeholderRE.ReplaceAllString(md.OneLine(s.Text), "`$0`")
		if s.Address != "" {
			text = md.Code(s.Address) + ": " + text
		}
		b.WriteString(lead + text + "\n")
		if s.Command != "" {
			command := strings.NewReplacer("\r", " ", "\n", " ").Replace(s.Command)
			fence := md.Fence(command)
			fmt.Fprintf(&b, "\n%s%ssh\n%s%s\n%s%s\n", pad, fence, pad, command, pad, fence)
		}
		if x := strings.TrimSpace(extra[i]); x != "" {
			// A reader can tell the model's text from the template's.
			b.WriteString("\n" + pad + ModelNoteMarker + "\n\n")
			for _, line := range strings.Split(x, "\n") {
				if line == "" {
					b.WriteString("\n")
				} else {
					b.WriteString(pad + line + "\n")
				}
			}
		}
		b.WriteString("\n")
	}

	_, err := io.WriteString(w, strings.TrimRight(b.String(), "\n")+"\n")
	return err
}

// placeholdersOf returns the distinct placeholders in the steps, sorted.
func placeholdersOf(rb Runbook) []string {
	seen := map[string]bool{}
	for _, s := range rb.Steps {
		for _, p := range placeholderRE.FindAllString(s.Text+" "+s.Command, -1) {
			seen[p] = true
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
