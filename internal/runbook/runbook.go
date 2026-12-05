// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// Procedure ids. They are shared with package controls.
const (
	DBRestore      = "db-restore"
	StorageRestore = "storage-restore"
	SecretRotate   = "secret-rotate"
	KeyRotate      = "key-rotate"
	CertRenew      = "cert-renew"
	ServiceScale   = "service-scale"
	RegionFailover = "region-failover"
	// FindingRespond is reserved: Plan does not return it until findings are
	// an input.
	FindingRespond = "finding-respond"
)

// Runbook is one procedure for one environment.
type Runbook struct {
	ID        string
	Title     string
	Resources []string // Terraform addresses, sorted
	Steps     []Step
}

// Step is one numbered step. Address is the Terraform address the step is
// about, if any; Command is one shell line from CommandTemplates, if any.
type Step struct {
	Text    string
	Address string
	Command string
}

type recipe func(r estate.Resource) []Step

type procedure struct {
	id      string
	title   string
	summary string
	recipes map[string]recipe // by resource type
}

// procedures is in the order Plan returns runbooks.
var procedures = []procedure{
	{DBRestore, "Restore a managed database",
		"Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.",
		dbRecipes},
	{StorageRestore, "Restore objects in storage",
		"Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.",
		storageRecipes},
	{SecretRotate, "Rotate a secret",
		"Write a new secret version, move consumers to it, and keep the old version until they have.",
		secretRecipes},
	{KeyRotate, "Rotate an encryption key",
		"Create a new key version. Existing data stays readable with the old version.",
		keyRecipes},
	{CertRenew, "Renew a certificate",
		"Check why a certificate is not renewing, renew it, and confirm the new expiry.",
		certRecipes},
	{ServiceScale, "Scale a service",
		"Change capacity by hand, then bring the code in line so the next apply does not undo it.",
		scaleRecipes},
	{RegionFailover, "Fail over to another region",
		"Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.",
		nil},
	{FindingRespond, "Respond to a finding", "", nil},
}

func procedureByID(id string) (procedure, bool) {
	for _, p := range procedures {
		if p.id == id {
			return p, true
		}
	}
	return procedure{}, false
}

// Plan returns the runbooks that apply to env: one per procedure that has at
// least one matching resource, in a fixed order, each listing those resources.
// It is deterministic.
func Plan(env estate.Environment) []Runbook {
	resources := append([]estate.Resource(nil), env.Resources...)
	sort.SliceStable(resources, func(i, j int) bool { return resources[i].Address < resources[j].Address })

	var out []Runbook
	for _, p := range procedures {
		var rb Runbook
		switch {
		case p.id == RegionFailover:
			rb = planFailover(p, resources)
		case p.recipes != nil:
			rb = planByType(p, env, resources)
		}
		if len(rb.Resources) > 0 {
			out = append(out, rb)
		}
	}
	return out
}

func planByType(p procedure, env estate.Environment, resources []estate.Resource) Runbook {
	rb := Runbook{ID: p.id, Title: p.title}
	seen := map[string]bool{}
	for _, r := range resources {
		fn, ok := p.recipes[r.Type]
		if !ok || seen[r.Address] {
			continue
		}
		seen[r.Address] = true
		rb.Resources = append(rb.Resources, r.Address)
		steps := fn(r)
		if p.id == DBRestore {
			steps = withRestoreSettings(r, steps, env, resources)
		}
		if p.id == ServiceScale && r.Type == "aws_ecs_service" {
			steps = withECSAutoscaling(r, steps, env, resources)
		}
		rb.Steps = append(rb.Steps, steps...)
	}
	return rb
}

// cloud is aws, azure or google, from the resource type's provider prefix.
func cloud(resourceType string) string {
	switch {
	case strings.HasPrefix(resourceType, "aws_"):
		return "aws"
	case strings.HasPrefix(resourceType, "azurerm_"), strings.HasPrefix(resourceType, "azapi_"):
		return "azure"
	case strings.HasPrefix(resourceType, "google_"):
		return "google"
	}
	return ""
}

// fill replaces the {address}, {root}, {region} and {account} holes of a
// command template with the resource's values.
func fill(tpl string, r estate.Resource) string {
	region, account := "<REGION>", "<ACCOUNT>"
	switch cloud(r.Type) {
	case "azure":
		account = "<SUBSCRIPTION_ID>"
	case "google":
		region, account = "global", "<PROJECT_ID>"
		if needsLocation(r.Type) {
			region = "<REGION>"
		}
	}
	orElse := func(v, fallback string) string {
		if v == "" || v[0] == '-' { // a value that starts with "-" would read as a flag
			return fallback
		}
		return shellWord(v)
	}
	root := r.Root
	if root == "" {
		root = "."
	}
	return strings.NewReplacer(
		"{address}", shellWord(r.Address),
		"{root}", shellWord(root),
		"{region}", orElse(r.Region, region),
		"{account}", orElse(r.Account, account),
	).Replace(tpl)
}

// cmd is a step with a command; note is a step without one.
func cmd(r estate.Resource, text, tpl string) Step {
	return Step{Text: text, Address: r.Address, Command: fill(tpl, r)}
}

func note(r estate.Resource, text string) Step {
	return Step{Text: text, Address: r.Address}
}

func sortStrings(s []string) { sort.Strings(s) }

// needsLocation reports whether the location of a Google Cloud resource type
// is not something to guess when the model has none. Cloud Run and GKE always
// live in a region or zone, so "global" is never a value their commands can
// take. A Cloud KMS key ring is in a region, a multi-region or global, and the
// key carries no location of its own, so a guess of "global" would send the
// command to a key ring that does not exist.
func needsLocation(typ string) bool {
	return strings.HasPrefix(typ, "google_cloud_run_") || strings.HasPrefix(typ, "google_container_") ||
		strings.HasPrefix(typ, "google_kms_")
}
