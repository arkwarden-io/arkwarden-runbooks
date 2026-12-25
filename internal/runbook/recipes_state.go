// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// planState builds state-recover: one set of steps for each root module of the
// environment that declares resources, for the backend its code configures.
// Nothing of the backend block but its type is read, so the bucket, key and
// account are placeholders.
func planState(p procedure, env estate.Environment, resources []estate.Resource) Runbook {
	rb := Runbook{ID: p.id, Title: p.title}
	first := map[string]estate.Resource{}
	listed := map[string]bool{}
	for _, r := range resources {
		if _, ok := first[r.Root]; !ok {
			first[r.Root] = r
		}
		if !listed[r.Address] {
			listed[r.Address] = true
			rb.Resources = append(rb.Resources, r.Address)
		}
	}
	roots := make([]string, 0, len(first))
	for root := range first {
		roots = append(roots, root)
	}
	sort.Strings(roots)
	for _, root := range roots {
		for _, s := range stateSteps(first[root], env.Backends[root]) {
			// The import names one resource; the other steps are about the root.
			if !strings.Contains(s.Command, " import ") {
				s = global(s)
			}
			rb.Steps = append(rb.Steps, s)
		}
	}
	return rb
}

// stateSteps are the steps for the root module of r, which names it in the
// commands.
func stateSteps(r estate.Resource, backend string) []Step {
	root := r.Root
	if root == "" {
		root = "."
	}
	kind := "The code configures no backend, so the state is a local file in that directory. If a wrapper such as Terragrunt sets the backend, use the steps for that backend instead."
	switch backend {
	case "cloud", "remote":
		kind = "Its state is in HCP Terraform or Terraform Enterprise."
	case "":
	default:
		kind = "It uses the " + md.Code(backend) + " backend."
	}
	head := []st{
		{"Root module " + md.Code(root) + ". " + kind + " Stop the pipelines and tell everyone who applies it to wait.", ""},
		{"Read the workspace in use. Each workspace has its own state.", tfWorkspace},
		{"Initialise. An error here is often the clue: access, a lock, a checksum or a missing object.", tfInit},
		{"Locked: the error shows Lock Info with an ID and who holds it. Make sure that run has stopped. Then release the lock. This cannot be undone.", tfForceUnlock},
		{"If it was only locked, stop when this plan exits 0. Exit code 2 means there are changes to read.", tfPlanExitcode},
	}
	var body []st
	switch backend {
	case "s3":
		body = []st{
			{"Check that versioning is Enabled on the state bucket. Without it there is no earlier version to go back to.", awsStateVersioning},
			{"Back up the current state object, even a damaged one.", awsStateCopy},
			{"List the versions. Note the VersionId of the current one and of the last good one.", awsStateVersions},
			{"Deleted object: the latest entry is a delete marker. Upload the last good version with the steps below; the marker does no harm.", ""},
			{"Download the last good version and read it: serial, lineage and the resources it holds.", awsStateGetVersion},
			{"Restore: upload that version as the newest one. It overwrites the current state; the earlier versions stay.", awsStateRestore},
			{"If the backend locks with a DynamoDB table and init reports a checksum mismatch, record the stored digest.", awsStateDigestGet},
			{"Then write the checksum from the error message. It overwrites the digest you recorded.", awsStateDigestPut},
			{"Rollback: upload the copy you took before the restore. It overwrites the current state.", awsStateRollback},
			{"Rollback: if you changed the digest, this overwrites it with the one you recorded, given as <STATE_DIGEST>.", awsStateDigestPut},
		}
	case "azurerm":
		body = []st{
			{"Check that blob versioning or soft delete is on for the state account.", azStateProps},
			{"Back up the current state blob, even a damaged one. A deleted blob cannot be downloaded by its name: go on to the list.", azStateCopy},
			{"List the versions, snapshots and deleted blobs. Note the current version and the last good one.", azStateVersions},
			{"Deleted blob, versioning off: undelete it (soft delete must be on and in retention), then take the copy above. With versioning off, an overwritten blob leaves a soft-deleted snapshot: undelete it too, then download the snapshot with --snapshot and its time in place of --version-id. With versioning on, undelete does not bring the blob back: download the last good version and upload it, as in the next two steps.", azStateUndelete},
			{"Download the last good version and read it: serial, lineage and the resources it holds.", azStateGetVersion},
			{"Restore: upload that version as the current blob. It overwrites the state.", azStateRestore},
			{"Rollback: upload the copy you took before the restore. It overwrites the current state.", azStateRollback},
		}
	case "gcs":
		body = []st{
			{"Check that versioning or soft delete is on for the state bucket.", gcStateDescribe},
			{"Back up the current state object, even a damaged one.", gcStateCopy},
			{"List the versions. The number after # is the version.", gcStateVersions},
			{"Deleted object with no earlier version listed: list the soft-deleted ones.", gcStateDeleted},
			{"Restore a soft-deleted version at the chosen number.", gcStateUndelete},
			{"Download the last good version and read it: serial, lineage and the resources it holds.", gcStateGetVersion},
			{"Restore: upload that version as the live object. It overwrites the state.", gcStateRestore},
			{"Rollback: upload the copy you took before the restore. It overwrites the current state.", gcStateRollback},
		}
	case "cloud", "remote":
		body = []st{
			{"Back up the current state. If this fails, download the version you want from the workspace's States page.", tfStatePull},
			{"In HCP Terraform, lock the workspace. Open its States page and find the last good version.", ""},
			{"Restore that version with the rollback option of its Advanced toggle. It makes a new state version from the old one and keeps the history. It needs permission to manage state. Without that option, download the version and push it with the command below.", ""},
			{"Push the downloaded version only when the rollback option is not there. -force skips the serial and lineage checks, so check the file first.", tfStatePushForce},
			{"Unlock the workspace.", ""},
			{"Rollback: use the same option on the version that was current before. Its number is on the States page.", ""},
		}
	case "":
		body = []st{
			{"Back up the current state file.", localStateCopy},
			{"Restore the backup Terraform wrote before its last change. Read it first, and go on only when the copy above exists. A workspace other than default keeps both files under `terraform.tfstate.d/`.", localStateRestore},
			{"Rollback: put the copy back. It overwrites the state file.", localStateRollback},
		}
	default:
		body = []st{
			{"Back up the current state. If Terraform cannot read it, copy it with the backend's own tools.", tfStatePull},
			{"Take the last good version from the backups of that backend and save it to a file. Read it: serial, lineage and the resources it holds.", ""},
			{"Push it. -force skips the serial and lineage checks, so check the file first.", tfStatePushForce},
			{"Rollback: push the copy you took the same way, with its file name in place of the old version.", ""},
		}
	}
	tail := []st{
		{"Check what the state now holds. It should list " + md.Code(r.Address) + " and the other resources of this root module.", tfStateList},
		{"Anything missing was created after that version. Import each one, as here for this resource. <IMPORT_ID> is its identifier in the cloud.", tfImport},
		{"No usable version at all: import every resource of the root module this way. The catalogue says what to look for.", ""},
		{"Plan. Recovery is complete only when this exits 0: no change. Do not apply while it shows a create for something that exists.", tfPlanExitcode},
		{"Delete the state files you downloaded. They hold secrets. Then start the pipelines again.", ""},
	}
	out := stepsFor(r, head...)
	out = append(out, stepsFor(r, body...)...)
	return append(out, stepsFor(r, tail...)...)
}
