// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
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
	// Facts is what the team wrote about the environment; nil without a facts
	// file.
	Facts *facts.Environment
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
	{DataRestore, "Restore a data store",
		"Restore into a new copy from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live data is never overwritten.",
		dataRecipes},
	{StateRecover, "Recover Terraform state",
		"Bring back state that is locked, damaged or lost. Stop every plan and apply first. Copy the state before changing it, and finish with a plan that shows no change.",
		nil},
	{ServiceDiagnose, "Diagnose a failing service",
		"First checks, all read-only. Note what you see and when before you change anything.",
		diagnoseRecipes},
	{ServiceRestart, "Restart a service",
		"Restart one service, check it, and know the way back. Run the diagnosis first: a restart can remove the evidence.",
		restartRecipes},
	{DNSChange, "Change a DNS record",
		"Save the zone, change the record in code, apply the saved plan and check the answer. The way back is the previous code.",
		dnsRecipes},
	{Decommission, "Decommission a resource",
		"Find what refers to it, back it up, then either take it out of Terraform and keep it, or destroy it.",
		retireRecipes},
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
	resources := env.Targets()
	sort.SliceStable(resources, func(i, j int) bool {
		if resources[i].Address != resources[j].Address {
			return resources[i].Address < resources[j].Address
		}
		return resources[i].Root < resources[j].Root
	})

	idx := newIndex(env, resources)
	var out []Runbook
	for _, p := range procedures {
		var rb Runbook
		switch {
		case p.id == RegionFailover:
			rb = planFailover(p, resources)
		case p.id == StateRecover:
			rb = planState(p, env, resources)
		case p.recipes != nil:
			rb = planByType(p, env, resources, idx)
		}
		if len(rb.Resources) > 0 {
			rb.Facts = env.Facts
			out = append(out, rb)
		}
	}
	return out
}

func planByType(p procedure, env estate.Environment, resources []estate.Resource, idx index) Runbook {
	rb := Runbook{ID: p.id, Title: p.title}
	// An address is unique only within a root module: two roots of one
	// environment can call the same module. Each (root, address) gets its own
	// steps, and a resource whose address is in several roots says which one
	// its steps are about.
	rootsOf := map[string]map[string]bool{}
	for _, r := range resources {
		if rootsOf[r.Address] == nil {
			rootsOf[r.Address] = map[string]bool{}
		}
		rootsOf[r.Address][r.Root] = true
	}
	type key struct{ root, address string }
	seen := map[key]bool{}
	listed := map[string]bool{}
	for _, r := range resources {
		fn, ok := p.recipes[r.Type]
		k := key{r.Root, r.Address}
		if !ok || seen[k] {
			continue
		}
		seen[k] = true
		if !listed[r.Address] {
			listed[r.Address] = true
			rb.Resources = append(rb.Resources, r.Address)
		}
		steps := fn(r)
		if p.id == DBRestore {
			steps = append(indexNote(r), withRestoreSettings(r, steps, idx)...)
		}
		steps = withContext(p.id, r, steps, idx)
		if p.id == ServiceScale && r.Type == "aws_ecs_service" {
			steps = withECSAutoscaling(r, steps, env, resources)
		}
		if len(rootsOf[r.Address]) > 1 {
			root := r.Root
			if root == "" {
				root = "."
			}
			steps = append([]Step{note(r, "This address is in more than one root module of this environment. The steps for the copy in the root module "+md.Code(root)+" follow; every command for it runs there.")}, steps...)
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

// fill replaces the {address}, {instance}, {root}, {region} and {account}
// holes of a command template with the resource's values.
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
	instance := r.Instance
	if instance == "" {
		instance = r.Address
	}
	return strings.NewReplacer(
		"{address}", shellWord(r.Address),
		"{instance}", shellWord(instance),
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
		strings.HasPrefix(typ, "google_kms_") || zonalOrRegional(typ)
}
