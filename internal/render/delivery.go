// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

func (h *handbook) delivery() string {
	roots := h.roots()
	if len(roots) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Delivery: %s\n\n", md.Code(h.env.Name))
	fmt.Fprintf(&b, "How %s is changed: its root modules, what each needs and what runs them. All of it is read from the repository. No default value and no backend setting is shown.\n\n", md.Code(h.env.Name))
	b.WriteString("Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. Review the plan before the apply.\n\n")
	for _, r := range roots {
		h.root(&b, r)
	}
	h.pipelines(&b)
	return withValues(b.String())
}

func (h *handbook) root(b *strings.Builder, r *input.Root) {
	name := md.Code(r.Dir)
	if r.Dir == "." {
		name = "the repository root"
	}
	fmt.Fprintf(b, "## Root module: %s\n\n", name)
	switch r.Backend {
	case "":
		b.WriteString("- State: no backend block, so the state is a local file.\n")
	case "cloud":
		b.WriteString("- State: HCP Terraform or a compatible service (`cloud` block).\n")
	default:
		fmt.Fprintf(b, "- State backend: %s.\n", md.Code(r.Backend))
	}
	if len(r.Engine) == 0 {
		b.WriteString("- Engine version: not pinned in the code.\n")
	}
	for _, e := range r.Engine {
		fmt.Fprintf(b, "- Engine version %s, set in %s.\n", md.Code(e.Value), fileLink(e.File, e.Line))
	}
	if r.LockFile != "" {
		fmt.Fprintf(b, "- Dependency lock file: %s.\n", fileLink(r.LockFile, 0))
	} else {
		b.WriteString("- Dependency lock file: none in the repository, so provider versions can differ between runs.\n")
	}
	required := false
	for _, v := range r.Variables {
		required = required || v.Required
	}
	if len(r.VarFiles) > 0 {
		var files []string
		for _, f := range r.VarFiles {
			files = append(files, fileLink(f, 0))
		}
		fmt.Fprintf(b, "- Variable files here: %s. Their contents are not read.\n", strings.Join(files, ", "))
	}
	b.WriteString("\n### Plan and apply\n\n")
	root := estate.Resource{Root: r.Dir}
	plan := runbook.TFPlanOut
	// Terraform loads terraform.tfvars and *.auto.tfvars by itself; any other
	// file has to be named, or the plan uses the defaults.
	named := slices.ContainsFunc(r.VarFiles, func(f string) bool {
		base := strings.TrimSuffix(path.Base(f), ".json")
		return base != "terraform.tfvars" && !strings.HasSuffix(base, ".auto.tfvars")
	})
	if named || required && len(r.VarFiles) > 0 {
		plan = runbook.TFPlanOutVar
	}
	shellBlock(b, []string{
		runbook.Fill(runbook.TFInit, root), runbook.Fill(plan, root), runbook.Fill(runbook.TFApplyPlan, root),
	})

	if len(r.Providers) > 0 {
		b.WriteString("### Providers\n\n| Provider | Constraint | Locked version |\n| --- | --- | --- |\n")
		for _, p := range r.Providers {
			fmt.Fprintf(b, "| %s | %s | %s |\n", md.CellCode(p.Source),
				dash(strings.Join(cellCodes(p.Constraints), ", ")), dash(codeIfSet(p.Locked)))
		}
		b.WriteString("\n")
	}
	if len(r.Variables) > 0 {
		b.WriteString("### Input variables\n\n| Name | Type | Needed | Sensitive | Declared in | Description |\n| --- | --- | --- | --- | --- | --- |\n")
		for _, v := range r.Variables {
			need, secret := "optional", "no"
			if v.Required {
				need = "required"
			}
			if v.Sensitive {
				secret = "yes"
			}
			fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s |\n", md.CellCode(v.Name), md.CellCode(v.Type), need, secret,
				fileLink(v.File, v.Line), dash(free(v.Description)))
		}
		b.WriteString("\n")
	}
}

func codeIfSet(s string) string {
	if s == "" {
		return ""
	}
	return md.CellCode(s)
}

func (h *handbook) pipelines(b *strings.Builder) {
	if len(h.hb.Pipelines) == 0 {
		return
	}
	b.WriteString("## Pipelines\n\nThe pipeline files of the repository. They are not split by environment. Secrets are listed by name only.\n\n")
	b.WriteString("| File | System | Name | Triggers | Environments | Secret names |\n| --- | --- | --- | --- | --- | --- |\n")
	var notes []string
	for _, p := range h.hb.Pipelines {
		file := fileLink(p.File, 0)
		secrets := cellCodes(p.Secrets)
		if p.InheritsSecrets {
			secrets = append(secrets, "all of the caller's")
		}
		for _, g := range p.Groups {
			secrets = append(secrets, "variable group "+free(g))
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s |\n", file, p.System, dash(free(p.Name)),
			dash(freeList(p.Triggers)), dash(freeList(p.Environments)), dash(strings.Join(secrets, ", ")))
		if p.Unread != "" {
			notes = append(notes, fmt.Sprintf("%s was not read: %s.", file, p.Unread))
		}
		if p.Includes {
			notes = append(notes, fmt.Sprintf("%s includes other files, which are not read.", file))
		}
	}
	b.WriteString("\n")
	for _, n := range notes {
		fmt.Fprintf(b, "- %s\n", n)
	}
}

func freeList(ss []string) string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = free(s)
	}
	return strings.Join(out, ", ")
}
