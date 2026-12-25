// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// task is one row of the maintenance calendar.
type task struct {
	id, every, why, how string
	procedures          []string // ids of the procedures that carry it out
	commands            []string
}

// planned keeps the ids that have a procedure in this environment.
func (h *handbook) planned(ids ...string) []string {
	var out []string
	for _, rb := range h.o.Runbooks {
		if slices.Contains(ids, rb.ID) {
			out = append(out, rb.ID)
		}
	}
	return out
}

func (h *handbook) rootCommands(tpl string, keep func(backend string, providers int) bool) []string {
	var out []string
	for _, r := range h.roots() {
		if keep(r.Backend, len(r.Providers)) {
			out = append(out, runbook.Fill(tpl, estate.Resource{Root: r.Dir}))
		}
	}
	return out
}

// MaintenanceTasks are the ids of every task the calendar can have, for the
// check of the intervals a facts file sets.
var MaintenanceTasks = []string{
	"drift-check",
	"provider-review",
	"state-check",
	"restore-test",
	"secret-rotate",
	"key-rotation-check",
	"cert-expiry-check",
	"access-key-rotate",
	"access-review",
	"alarm-review",
	"log-retention-review",
	"dns-review",
	"capacity-review",
	"failover-test",
	"pipeline-secret-review",
}

// tasks are the rows this environment needs, in a fixed order.
func (h *handbook) tasks() []task {
	var out []task
	add := func(when bool, t task) {
		if when {
			if every := h.o.Intervals[t.id]; every != "" {
				t.every = every
			}
			out = append(out, t)
		}
	}
	all := func(string, int) bool { return true }
	has := func(types []string) bool { return len(h.ofTypes(types...)) > 0 }

	drift := h.rootCommands(runbook.TFDrift, all)
	add(len(h.rs) > 0 && len(drift) > 0, task{id: "drift-check", every: "7d",
		why: "Changes made outside the code are undone or surprise you at the next apply.",
		how: "Plan each root module. Exit code 2 means the plan has changes: find out who made them.", commands: drift})
	providers := h.rootCommands(runbook.TFProviders, func(_ string, n int) bool { return n > 0 })
	add(len(providers) > 0, task{id: "provider-review", every: "90d",
		why: "Old providers miss fixes, and a large jump is harder than several small ones.",
		how: "Compare the versions in [delivery.md](delivery.md) with the current releases. Upgrade in a pull request and read its plan.", commands: providers})
	state := h.rootCommands(runbook.TFStateList, all)
	add(len(state) > 0 && len(h.rs) > 0, task{id: "state-check", every: "90d",
		why: "Without its state Terraform cannot manage what exists.",
		how: "Check that the state can be read and that an older version of it can be brought back.", commands: state,
		procedures: h.planned(runbook.StateRecover)})
	restore := h.planned(runbook.DBRestore, runbook.StorageRestore, runbook.DataRestore)
	add(len(restore) > 0, task{id: "restore-test", every: "90d",
		why: "A backup that has never been restored is not known to work.",
		how: "Restore into a new resource, check the data, then remove it.", procedures: restore})
	add(has(secretTypes), task{id: "secret-rotate", every: "90d",
		why: "A secret that never changes stays usable by anyone who once saw it.",
		how: "Rotate each secret listed in [access.md](access.md).", procedures: h.planned(runbook.SecretRotate),
		commands: commandsFor(h.rs, secretCommands)})
	add(has(keyTypes), task{id: "key-rotation-check", every: "365d",
		why: "Key rotation can be switched off, or never have been on.",
		how: "Check the rotation setting and date of each key listed in [access.md](access.md).", procedures: h.planned(runbook.KeyRotate)})
	add(has(certTypes), task{id: "cert-expiry-check", every: "30d",
		why: "An expired certificate stops traffic, and automatic renewal can fail without notice.",
		how: "Read the expiry dates. Renew what is due.", procedures: h.planned(runbook.CertRenew),
		commands: commandsFor(h.rs, certCommands)})
	add(has(accessKeyTypes) || has([]string{"aws_iam_user"}), task{id: "access-key-rotate", every: "90d",
		why: "Long-lived keys and client secrets are the credentials most often leaked.",
		how: "List them with their age. Replace old ones and delete unused ones.", commands: commandsFor(h.rs, accessKeyCommands)})
	add(has(identityTypes), task{id: "access-review", every: "90d",
		why:      "Permissions grow and are rarely taken back.",
		how:      "Review each identity in [access.md](access.md): what it may do, and whether it is still used.",
		commands: commandsFor(h.rs, identityCommands)})
	add(has(alarmTypes) || has(watchedTypes), task{id: "alarm-review", every: "90d",
		why:      "An alarm that cannot fire, or that nobody receives, protects nothing.",
		how:      "Check that each alarm has data and someone to tell, and look at what [monitoring.md](monitoring.md) lists with no alarm.",
		commands: commandsFor(h.rs, alarmCommands)})
	add(has(awsLogTypes) || has(azureLogTypes) || has(googleLogTypes), task{id: "log-retention-review", every: "180d",
		why: "Logs kept for ever cost money; logs kept too briefly are gone when needed.",
		how: "Check how long each log store keeps its data.", commands: commandsFor(h.rs, logCommands)})
	var zones []string
	for _, s := range networkSections {
		if s.heading == "DNS zones" {
			zones = s.types
		}
	}
	add(has(zones), task{id: "dns-review", every: "180d",
		why:      "A record that points at something removed can be taken over by someone else.",
		how:      "Check that each record in the zones listed in [network.md](network.md) still has a target you own.",
		commands: commandsFor(h.ofTypes(zones...), networkCommands), procedures: h.planned(runbook.DNSChange)})
	scale := h.planned(runbook.ServiceScale)
	add(len(scale) > 0, task{id: "capacity-review", every: "90d",
		why: "Limits set for last year's load fail at this year's peak.",
		how: "Compare the peak load with the capacity and the maximum of each service.", procedures: scale})
	failover := h.planned(runbook.RegionFailover)
	add(len(failover) > 0, task{id: "failover-test", every: "180d",
		why: "A second region that has never taken the traffic may not be able to.",
		how: "Rehearse the move and the move back.", procedures: failover})
	add(len(h.rs) > 0 && h.pipelinesUseSecrets(), task{id: "pipeline-secret-review", every: "180d",
		why: "A pipeline secret can change the estate from outside it.",
		how: "For each secret name in [delivery.md](delivery.md), check that it is still needed and when it was last changed."})
	return out
}

func (h *handbook) pipelinesUseSecrets() bool {
	for _, p := range h.hb.Pipelines {
		if len(p.Secrets)+len(p.Groups) > 0 || p.InheritsSecrets {
			return true
		}
	}
	return false
}

func (h *handbook) maintenance() string {
	tasks := h.tasks()
	if len(tasks) == 0 {
		return ""
	}
	env := md.Code(h.env.Name)
	intervals := "The intervals are defaults: set your own under `maintenance` in `" + facts.Name + "`."
	var b strings.Builder
	fmt.Fprintf(&b, "# Maintenance calendar: %s\n\nWhat to review in %s and how often. There is a row only for what the code declares. %s\n\n", env, env, intervals)
	b.WriteString("| Task | Every | Why |\n| --- | --- | --- |\n")
	for _, t := range tasks {
		fmt.Fprintf(&b, "| [%s](#%s) | %s | %s |\n", md.Code(t.id), t.id, free(t.every), t.why)
	}
	b.WriteString("\n")
	for _, t := range tasks {
		fmt.Fprintf(&b, "## %s\n\n%s", t.id, t.how)
		if len(t.procedures) > 0 {
			refs := make([]string, len(t.procedures))
			for i, id := range t.procedures {
				refs[i] = h.runbookRef(id)
			}
			fmt.Fprintf(&b, " Procedure: %s.", strings.Join(refs, ", "))
		}
		b.WriteString("\n\n")
		shellBlock(&b, t.commands)
	}
	return withValues(b.String())
}
