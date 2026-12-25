// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"slices"
	"strings"
)

// Class is what running a command does to the cloud and to the Terraform state.
type Class string

// The classes of a step's command.
const (
	// Read changes nothing there. Writing a copy to a file on the operator's
	// machine is Read.
	Read Class = "Read"
	// Change creates or alters something.
	Change Class = "Change"
	// Destroy deletes, overwrites, stops, promotes, unlocks or cannot be taken
	// back.
	Destroy Class = "Destroy"
)

// ClassOf returns the class of a command one of CommandTemplates produced.
func ClassOf(line string) (Class, bool) {
	tpl, ok := templateOf(strings.TrimSpace(line))
	if !ok {
		return "", false
	}
	return classOf(tpl), true
}

// commandPath is the program and subcommand words of a template, without flags
// and arguments: "aws rds describe-db-instances", "terraform state rm".
func commandPath(tpl string) []string {
	f := strings.Fields(tpl)
	path := f[:1]
	for _, w := range f[1:] {
		if strings.HasPrefix(w, "-") {
			if len(path) > 1 {
				break
			}
			continue // terraform -chdir=... and bq --project_id=... come first
		}
		if strings.ContainsAny(w, `<>{}/:.'"$=`) {
			break
		}
		path = append(path, w)
	}
	return path
}

// classByCommand holds the commands whose last word does not say what they do.
var classByCommand = map[string]Class{
	"aws secretsmanager put-secret-value":               Change, // a new version
	"aws acm renew-certificate":                         Change,
	"az storage blob undelete":                          Change,
	"gcloud sql export sql":                             Change, // to a bucket
	"terraform providers":                               Read,
	"gcloud sql backups restore":                        Destroy, // overwrites the target instance
	"gcloud storage restore":                            Destroy, // replaces the live object
	"gcloud redis instances import":                     Destroy, // overwrites the target instance
	"az redis import":                                   Destroy, // overwrites the target cache
	"az storage blob copy start":                        Destroy, // overwrites the destination blob
	"aws s3api copy-object":                             Destroy, // overwrites the destination object
	"aws route53 change-resource-record-sets":           Destroy, // overwrites records
	"gcloud dns record-sets update":                     Destroy, // overwrites the record
	"aws autoscaling start-instance-refresh":            Destroy, // terminates instances
	"gcloud compute instances reset":                    Destroy, // hard power cycle
	"aws autoscaling cancel-instance-refresh":           Change,
	"aws ec2 reboot-instances":                          Change,
	"az sql db replica set-primary":                     Destroy, // moves the primary, can lose data
	"az sql failover-group set-primary":                 Destroy, // the same, for the whole group
	"aws eks update-kubeconfig":                         Read,    // the operator's kubeconfig only
	"aws s3 sync":                                       Read,    // to a local directory
	"az network dns zone export":                        Read,    // to a local file
	"az network private-dns zone export":                Read,
	"gcloud dns record-sets export":                     Read,
	"git grep":                                          Read,
	"dig":                                               Read,
	"pg_dump":                                           Read,
	"mysqldump":                                         Read,
	"terraform import":                                  Change,
	"terraform state rm":                                Change, // the resource keeps running
	"aws docdb modify-db-cluster":                       Change,
	"az monitor log-analytics workspace list":           Read,
	"gcloud compute instance-groups managed wait-until": Read,
	"gcloud compute instance-groups managed rolling-action stop-proactive-update": Change,
}

var (
	readVerbs   = []string{"access", "describe", "events", "get", "grep", "head", "init", "list", "logs", "ls", "plan", "pull", "read", "show", "status", "tail", "test"}
	changeVerbs = []string{"activate", "add", "attach", "backup", "bind", "clone", "copy", "create", "disable", "enable", "export", "import", "register", "resize", "restart", "restore", "rotate", "scale", "set", "snapshot", "start", "update"}
)

// localDestination reports whether the last argument of a copy is a file or a
// directory of the operator's.
func localDestination(f []string) bool {
	last := ""
	for i := 1; i < len(f); i++ {
		switch {
		case f[i] == "--project" || f[i] == "--project_id":
			i++
		case !strings.HasPrefix(f[i], "-"):
			last = f[i]
		}
	}
	return strings.HasSuffix(last, "_FILE>") || strings.HasSuffix(last, "_DIR>")
}

// classOf derives a template's class from its command. A verb it does not know
// is Destroy: a new recipe has to earn a milder class.
func classOf(tpl string) Class {
	f := strings.Fields(tpl)
	path := commandPath(tpl)
	if slices.Contains(path, "wait") {
		return Read
	}
	if c, ok := classByCommand[strings.Join(path, " ")]; ok {
		return c
	}
	// Traffic Manager: a disabled endpoint stops receiving clients.
	if strings.Contains(tpl, "--endpoint-status Disabled") {
		return Destroy
	}
	last := path[len(path)-1]
	switch {
	case last == "cp":
		// A copy to a file of the operator's is a backup; a copy of one table
		// to a new one adds; anything else overwrites what is there.
		switch {
		case localDestination(f):
			return Read
		case f[0] == "bq":
			return Change
		}
		return Destroy
	case last == "download", last == "download-batch":
		return Read
	case f[0] == "kubectl" && (path[1] == "describe" || path[1] == "get" || path[1] == "logs"):
		return Read
	}
	verb, _, _ := strings.Cut(last, "-")
	if slices.Contains(readVerbs, verb) {
		return Read
	}
	if slices.Contains(changeVerbs, verb) {
		return Change
	}
	return Destroy
}
