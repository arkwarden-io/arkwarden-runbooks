// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

// Package estate is the model every generator reads: one environment's
// resources, module calls and the references between them, built by package
// input from the Terraform in the repository and ArkWarden Import's
// inventory/v1 and graph/v1 files.
//
// It carries no attribute values: only what graph/v1 and inventory/v1 already
// carry (type, address, file, module, environment, account, region, tags that
// inventory/v1 keeps) so the redaction those files applied still holds.
package estate

// InstanceKey stands in for the index of a count or for_each instance in
// Resource.Instance.
const InstanceKey = "[<INSTANCE_KEY>]"

// Estate is everything known about one repository, grouped by environment.
type Estate struct {
	// Cloud is aws, azure or google.
	Cloud string
	// Repo is the repository root the Terraform paths are relative to.
	Repo string
	// Commit is the commit the Terraform was read at, if known.
	Commit string
	// Environments are sorted by name. A repository with no environments has
	// one, named "default".
	Environments []Environment
}

// Environment is one environment's resources, modules and edges.
type Environment struct {
	Name      string
	Roots     []string   // root module directories, relative to Repo
	Resources []Resource // sorted by Address
	Modules   []Module   // sorted by Address
	Edges     []Edge     // sorted by From, then To
	Omitted   []Omission // what Import left out, and why
}

// Resource is one managed resource.
type Resource struct {
	Address  string            // full Terraform address, e.g. module.db.aws_db_instance.main
	Type     string            // e.g. aws_db_instance
	Provider string            // e.g. aws
	File     string            // file that declares it, relative to Repo
	Line     int               // line of the resource block, 1-based; 0 if unknown
	Module   string            // address of the enclosing module call, "" for the root
	Root     string            // root module directory, relative to Repo
	Account  string            // account, subscription or project, as graph/v1 names it
	Region   string            // "" if global
	Tags     map[string]string // only the tags inventory/v1 keeps (owner and the like)
	// Instance is Address with an index placeholder, InstanceKey, after
	// each segment (the resource or one of its enclosing module calls) that is
	// declared with count or for_each, so a command can name one instance.
	// It is empty when no segment is.
	Instance string
}

// Module is one module call.
type Module struct {
	Address string // module.<name>, nested as module.a.module.b
	Source  string // registry source or local path
	Version string
	File    string
	Line    int // line of the module block, 1-based; 0 if unknown
	Root    string
}

// Edge is a reference the configuration writes from one address to another.
type Edge struct {
	From string
	To   string
}

// Omission is a resource Import found but did not bring into code.
type Omission struct {
	Type    string
	ID      string // as inventory/v1 names it (may be hashed by its redaction)
	Reason  string
	Account string // account, subscription or project the resource is in, as inventory/v1 names it
}
