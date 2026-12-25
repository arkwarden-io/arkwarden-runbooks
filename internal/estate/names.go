// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package estate

// Names are what a resource is called. The name is the one attribute value the
// documents print; a value that looks like a secret is never kept.
type Names struct {
	// Cloud is the name inventory/v1 gives: what the cloud had at the import.
	Cloud string
	// Code is the name the Terraform gives, when it is a literal.
	Code string
	// SetBy lists what the naming argument refers to when it is not a literal,
	// such as var.name.
	SetBy []string
	// Generated is set when the code leaves the name to the provider.
	Generated bool
	// GraphAt is the earlier address the graph still has the resource at.
	GraphAt string
}

// Why a resource is not this repository's to act on: inventory/v1's owner kinds.
const (
	HeldTeam    = "team"
	HeldUnclear = "unclear"
)

// Other is a resource another team manages, or one with no owner decided.
type Other struct {
	Type, Name, Account, Region string
	Held                        string // HeldTeam or HeldUnclear
	Team                        string // the owning team, for HeldTeam
	Hint                        string // the likely team, for HeldUnclear
	Address                     string // set when the code declares it
}

// Targets are the resources a procedure may act on: those in this code that no
// other team manages. One with no owner decided stays: this repository runs it.
func (e Environment) Targets() []Resource {
	var out []Resource
	for _, r := range e.Resources {
		if r.Held != HeldTeam {
			out = append(out, r)
		}
	}
	return out
}
