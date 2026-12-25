// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"cmp"
	"slices"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// inventoryIndex finds the inventory entry of a resource.
type inventoryIndex map[[3]string]inventoryResource

func newInventoryIndex(inv *inventoryDoc) inventoryIndex {
	x := inventoryIndex{}
	for _, r := range inv.Resources {
		x[[3]string{r.Type, r.ID, r.Account}] = r
	}
	return x
}

func heldKind(owner string) string {
	if owner == estate.HeldTeam || owner == estate.HeldUnclear {
		return owner
	}
	return ""
}

// apply gives a resource in code what its inventory entry says of it.
func (e inventoryResource) apply(r *estate.Resource) {
	if safeName(e.Name) {
		r.Names.Cloud = e.Name
	}
	r.Held = heldKind(e.Owner)
}

func (e inventoryResource) other(address string) estate.Other {
	o := estate.Other{Type: e.Type, Name: e.ID, Account: e.Account, Region: e.Region, Held: heldKind(e.Owner), Address: address}
	if safeName(e.Name) {
		o.Name = e.Name
	}
	switch o.Held {
	case estate.HeldTeam:
		o.Team = e.Team
	case estate.HeldUnclear:
		o.Hint = e.TeamHint
	}
	return o
}

// attachOthers gives each environment the inventory's resources of other teams
// and those with no owner: the ones its code declares, and those of accounts it
// owns or that no environment owns. Without a graph node, a resource in code is
// matched by its type and name, so that no procedure targets another team's.
func attachOthers(envs map[string]*estate.Environment, envAccounts map[string]map[string]bool, inv *inventoryDoc, entries map[string]map[int]inventoryResource) {
	declared := map[[3]string]bool{} // entries some environment's code declares
	for name, env := range envs {
		for i := range env.Resources {
			r := &env.Resources[i]
			entry, ok := entries[name][i] // found through the graph
			if !ok {
				for _, e := range inv.Resources {
					if heldKind(e.Owner) != "" && e.Type == r.Type && r.Names.Code != "" &&
						(estate.SameName(r.Provider, r.Names.Code, e.Name) || estate.SameName(r.Provider, r.Names.Code, e.ID)) && (r.Account == "" || r.Account == e.Account) {
						entry, ok = e, true
						e.apply(r)
						break
					}
				}
			}
			if ok && heldKind(entry.Owner) != "" {
				declared[[3]string{entry.Type, entry.ID, entry.Account}] = true
				envs[name].Others = append(envs[name].Others, entry.other(r.Address))
			}
		}
	}
	for _, e := range inv.Resources {
		if heldKind(e.Owner) == "" || declared[[3]string{e.Type, e.ID, e.Account}] {
			continue
		}
		for name, env := range envs {
			if envAccounts[name][e.Account] || !accountKnown(envAccounts, e.Account) {
				env.Others = append(env.Others, e.other(""))
			}
		}
	}
	for _, env := range envs {
		slices.SortFunc(env.Others, func(a, b estate.Other) int {
			return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Account, b.Account), cmp.Compare(a.Address, b.Address))
		})
	}
}
