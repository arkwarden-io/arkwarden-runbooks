// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"fmt"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// impacts says, per procedure, what running it does to the service.
var impacts = map[string]string{
	DBRestore:      "The live database keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy.",
	StorageRestore: "None for the application's other data. The restored objects change under anything that reads them.",
	SecretRotate:   "A consumer that still holds the old value can fail to authenticate until it is restarted or refreshed.",
	KeyRotate:      "None expected: old versions keep decrypting. A consumer that names a key version needs the new one.",
	CertRenew:      "None for a renewal. A replacement changes what listeners serve, and clients that pin the certificate fail.",
	ServiceScale:   "Scaling out adds capacity without interruption. Scaling in can end requests in progress, and some changes restart instances.",
	RegionFailover: "An interruption for clients until DNS answers change. Writes not yet replicated are lost, and promoting a replica cannot be undone.",
}

// IDs returns the id of every procedure, in the order Plan returns them.
func IDs() []string {
	out := make([]string, len(procedures))
	for i, p := range procedures {
		out[i] = p.id
	}
	return out
}

// Title is the title of a procedure, or its id when there is none.
func Title(id string) string {
	if p, ok := procedureByID(id); ok {
		return p.title
	}
	return id
}

// writeBefore writes what a reader needs to know before the first step: who
// owns this, who to call, what it does to the service, the targets the team
// set and the permissions the commands need.
func writeBefore(b *strings.Builder, rb Runbook) {
	f := rb.Facts
	if f == nil {
		f = &facts.Environment{}
	}
	b.WriteString("## Before you start\n\n")
	line := func(label, value string) {
		if value == "" {
			value = facts.NotRecorded
		}
		fmt.Fprintf(b, "- %s: %s\n", label, value)
	}
	line("Owner", md.Text(f.Owner))
	line("Escalation", contactList(f.Escalation))
	line("Last tested", lastTested(f, rb))
	if d := f.Procedures[rb.ID].ExpectedDuration; d != "" {
		line("Expected duration", md.Text(d))
	}
	line("Service impact", impacts[rb.ID])
	writeTargets(b, f, rb.Resources)
	writePermissions(b, rb)
	b.WriteString("\n")
}

func contactList(cs []facts.Contact) string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		switch {
		case c.Contact == "":
			out = append(out, md.Text(c.Name))
		case c.Name == "":
			out = append(out, md.Text(c.Contact))
		default:
			out = append(out, md.Text(c.Name)+" ("+md.Text(c.Contact)+")")
		}
	}
	return strings.Join(out, ", then ")
}

// tested is a test date and, when recorded, how it went.
func tested(date, result string) string {
	switch {
	case date == "":
		return ""
	case result == "":
		return date
	}
	return date + ", " + result
}

func lastTested(f *facts.Environment, rb Runbook) string {
	p := f.Procedures[rb.ID]
	if s := tested(p.LastTest, p.Result); s != "" {
		return s
	}
	for _, a := range rb.Resources {
		if f.Recovery[a].LastTest != "" {
			return "see the recovery targets below"
		}
	}
	return ""
}

func writeTargets(b *strings.Builder, f *facts.Environment, resources []string) {
	recorded := slices.ContainsFunc(resources, func(a string) bool {
		r := f.Recovery[a]
		return r.RTO != "" || r.RPO != "" || r.LastTest != ""
	})
	if !recorded {
		fmt.Fprintf(b, "- Recovery targets: %s\n", facts.NotRecorded)
		return
	}
	b.WriteString("\n### Recovery targets\n\n| Resource | RTO | RPO | Last tested |\n| --- | --- | --- | --- |\n")
	cell := func(s string) string {
		if s == "" {
			return facts.NotRecorded
		}
		return md.Text(s)
	}
	for _, a := range resources {
		r := f.Recovery[a]
		fmt.Fprintf(b, "| %s | %s | %s | %s |\n", md.CellCode(a), cell(r.RTO), cell(r.RPO), cell(tested(r.LastTest, r.Result)))
	}
}

// clouds is the order permissions are listed in, and how each command of one
// begins.
var clouds = []struct{ program, name string }{
	{"terraform", "Terraform"}, {"aws", "AWS"}, {"az", "Azure"}, {"gcloud", "Google Cloud"},
	{"kubectl", "Kubernetes"}, {"database", "Database"}, {"local", "This machine"},
}

// groupOf is the entry of clouds a program's needs are listed under.
func groupOf(program string) string {
	switch program {
	case "bq":
		return "gcloud"
	case "pg_dump", "mysqldump":
		return "database"
	case "cp", "git", "dig":
		return "local"
	}
	return program
}

// identifiers reports whether a group's needs are permission names; those of
// the others are sentences.
func identifiers(group string) bool {
	return group == "aws" || group == "az" || group == "gcloud"
}

// writePermissions lists what the runbook's commands need. It is read off the
// commands themselves, so it cannot name more or less than the steps do.
func writePermissions(b *strings.Builder, rb Runbook) {
	need := map[string]map[string]bool{}
	for _, s := range rb.Steps {
		tpl, ok := templateOf(s.Command)
		if !ok {
			continue
		}
		program, _, _ := strings.Cut(tpl, " ")
		program = groupOf(program)
		if need[program] == nil {
			need[program] = map[string]bool{}
		}
		for _, p := range permissions[tpl] {
			need[program][p] = true
		}
	}
	if len(need) == 0 {
		return
	}
	b.WriteString("\n### Permissions needed\n\nFor the commands below, on the resources they name. Encrypted data can also need use of its key.\n\n")
	for _, c := range clouds {
		if len(need[c.program]) == 0 {
			continue
		}
		// Writing the state includes reading it.
		if need[c.program][tfStateWrite] {
			delete(need[c.program], tfStateRead)
		}
		names := make([]string, 0, len(need[c.program]))
		for p := range need[c.program] {
			if identifiers(c.program) {
				name, rest, _ := strings.Cut(p, " ")
				p = strings.TrimSpace(md.Code(name) + " " + rest)
			}
			names = append(names, p)
		}
		slices.Sort(names)
		sep := ", "
		if !identifiers(c.program) {
			sep = "; "
		}
		fmt.Fprintf(b, "- %s: %s\n", c.name, upperFirst(strings.Join(names, sep)))
	}
}

func upperFirst(s string) string {
	if s == "" || s[0] == '`' {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
