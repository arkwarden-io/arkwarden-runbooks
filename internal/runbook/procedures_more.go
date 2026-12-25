// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// Procedure ids of the further procedures, shared with package controls.
const (
	DataRestore     = "data-restore"
	StateRecover    = "state-recover"
	ServiceDiagnose = "service-diagnose"
	ServiceRestart  = "service-restart"
	DNSChange       = "dns-change"
	Decommission    = "resource-decommission"
)

// st is a recipe line: a step's text and its command template, "" for a note.
type st struct{ text, tpl string }

func stepsFor(r estate.Resource, lines ...st) []Step {
	out := make([]Step, 0, len(lines))
	for _, l := range lines {
		if l.tpl == "" {
			out = append(out, note(r, l.text))
			continue
		}
		out = append(out, cmd(r, l.text, l.tpl))
	}
	return out
}

// fixed is the recipe that writes the same lines for every resource of a type.
func fixed(lines ...st) recipe {
	return func(r estate.Resource) []Step { return stepsFor(r, lines...) }
}

// zonalOrRegional reports whether the Google Cloud resource type lives in a
// region or zone that "global" must never stand in for.
func zonalOrRegional(typ string) bool {
	for _, p := range []string{
		"google_alloydb_", "google_compute_instance_group_manager", "google_compute_region_",
		"google_cloudfunctions2_", "google_filestore_", "google_firestore_", "google_redis_",
	} {
		if strings.HasPrefix(typ, p) {
			return true
		}
	}
	return false
}

// withContext adds the steps that need the rest of the environment.
func withContext(id string, r estate.Resource, steps []Step, idx index) []Step {
	switch id {
	case Decommission:
		out := []Step{
			cmd(r, "Confirm Terraform tracks the resource you are about to remove.", tfStateShow),
			note(r, references(idx.referrers[r.Address])),
			cmd(r, "Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.", gitGrep),
		}
		if r.Instance != "" {
			out = append([]Step{note(r, "This address is declared with count or for_each, directly or through its module call. The state commands name one instance: replace <INSTANCE_KEY> with its index. Removing the block removes every instance.")}, out...)
		}
		out = append(out, steps...)
		return append(out, retireEnding(r)...)
	case DataRestore:
		if r.Instance != "" {
			return append(indexNote(r), steps...)
		}
	}
	return steps
}

type (
	place struct{ typ, module, root string }
	edge  struct{ from, to string }
)

// index answers what a resource's steps ask about the rest of the environment.
// It is built once for a plan: an estate of thousands must not be searched
// again for every resource.
type index struct {
	places map[place][]estate.Resource // the targets, in the plan's order
	uses   map[edge]bool
	// referrers lists, for each address, the resources and module calls of the
	// environment the code shows referring to it.
	referrers map[string][]string
}

func newIndex(env estate.Environment, resources []estate.Resource) index {
	idx := index{places: map[place][]estate.Resource{}, uses: map[edge]bool{}, referrers: map[string][]string{}}
	for _, r := range resources {
		p := place{r.Type, r.Module, r.Root}
		idx.places[p] = append(idx.places[p], r)
	}
	known := map[string]bool{}
	for _, c := range env.Resources {
		known[c.Address] = true
	}
	for _, m := range env.Modules {
		known[m.Address] = true
	}
	for _, e := range env.Edges {
		if k := (edge{e.From, e.To}); !idx.uses[k] {
			idx.uses[k] = true
			if known[e.From] {
				idx.referrers[e.To] = append(idx.referrers[e.To], md.Code(e.From))
			}
		}
	}
	for _, from := range idx.referrers {
		sort.Strings(from)
	}
	return idx
}

// references says what refers to a resource, those of other teams included:
// they break too.
func references(from []string) string {
	if len(from) == 0 {
		return "The code shows nothing in this environment referring to it. That is not proof that nothing uses it."
	}
	return "The code shows these referring to it: " + strings.Join(from, ", ") + ". Change or remove each one first, in the same change or an earlier one."
}
