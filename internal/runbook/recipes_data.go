// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"strconv"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

var dbRecipes = map[string]recipe{
	"aws_db_instance":                    awsDBInstance,
	"aws_rds_cluster":                    awsAuroraCluster,
	"azurerm_mssql_database":             azureSQLDatabase,
	"azurerm_postgresql_flexible_server": azurePostgres,
	"azurerm_mysql_flexible_server":      azureMySQL,
	"google_sql_database_instance":       googleSQL,
}

// swapAddress moves the Terraform address from the live database to the
// restored one.
func swapAddress(r estate.Resource, noun string) []Step {
	return []Step{
		cmd(r, "Terraform: release the address from the old "+noun+". It keeps running; delete it by hand once the new one has carried traffic.", tfStateRm),
		cmd(r, "Import the restored "+noun+" under the same address. <IMPORT_ID> is its identifier.", tfImport),
		note(r, "Change the name in the code to the restored one, and any setting the restore changed."),
		cmd(r, "Plan: expect no changes. A diff means the code and the restored "+noun+" disagree: fix the code, not the "+noun+".", tfPlanTarget),
		cmd(r, "Terraform: plan the whole root module. The targeted plan above hides what depends on the "+noun+", such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.", tfPlanExitcode),
	}
}

// indexNote warns, for a resource declared with count or for_each, that the
// state commands name one instance: the address without an index covers every
// instance, so state rm would release them all.
func indexNote(r estate.Resource) []Step {
	if r.Instance == "" {
		return nil
	}
	what := "resources"
	if _, ok := dbRecipes[r.Type]; ok {
		what = "databases"
	}
	return []Step{note(r, "This address is declared with count or for_each, directly or through its module call, so it stands for several "+what+". The Terraform state commands name one instance: replace <INSTANCE_KEY> with the index of the one you are restoring, and restore one at a time. The address without an index would release every instance from the state.")}
}

// rollbackSwap undoes swapAddress.
func rollbackSwap(r estate.Resource, noun string) []Step {
	var steps []Step
	// A volume or disk is attached, not addressed: its own steps put it back.
	if noun != "volume" && noun != "disk" {
		steps = append(steps, note(r, "Rollback: point the application back at the old "+noun+". Do this first; it is the only step that restores service. What was written to the restored "+noun+" since the cut-over is not in the old one: copy across what matters."))
	}
	return append(steps,
		cmd(r, "Rollback: release the address from the restored "+noun+".", tfStateRm),
		cmd(r, "Rollback: import the old "+noun+" back under the address, and revert the code change. <IMPORT_ID> is its identifier.", tfImport),
	)
}

func awsDBInstance(r estate.Resource) []Step {
	s := []Step{
		cmd(r, "Confirm Terraform tracks the instance you are about to restore.", tfStateShow),
		cmd(r, "Check that backups are on and note the latest restorable time.", awsRDSDescribe),
		cmd(r, "Snapshot the live instance so the restore can be undone.", awsRDSSnapshot),
		cmd(r, "Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults. It is also single-AZ: turn Multi-AZ on if the live one has it.", awsRDSRestorePITR),
		cmd(r, "To restore a snapshot instead, list them.", awsRDSListSnapshots),
		cmd(r, "Restore the chosen snapshot to a new instance, with the same three settings, and check Multi-AZ.", awsRDSRestoreSnapshot),
		cmd(r, "Wait until the new instance is available.", awsRDSWaitInstance),
		cmd(r, "Get its endpoint. Check row counts and the newest rows before anything points at it.", awsRDSEndpoint),
		note(r, "Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates."),
	}
	s = append(s, swapAddress(r, "instance")...)
	return append(s, rollbackSwap(r, "instance")...)
}

func awsAuroraCluster(r estate.Resource) []Step {
	s := []Step{
		cmd(r, "Confirm Terraform tracks the cluster you are about to restore.", tfStateShow),
		cmd(r, "Check that backups are on and note the latest restorable time.", awsAuroraDescribe),
		cmd(r, "Snapshot the live cluster so the restore can be undone.", awsAuroraSnapshot),
		cmd(r, "Restore to a new cluster at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.", awsAuroraRestorePITR),
		cmd(r, "To restore a snapshot instead, list them.", awsAuroraListSnapshots),
		cmd(r, "Restore the chosen snapshot to a new cluster, with the same three settings.", awsAuroraRestoreSnapshot),
		cmd(r, "Wait until the new cluster is available.", awsAuroraWaitCluster),
		cmd(r, "Add a writer: a restored cluster has no instances.", awsAuroraCreateInstance),
		cmd(r, "Wait until the writer is available.", awsRDSWaitInstance),
		cmd(r, "Get the cluster endpoint. Check row counts and the newest rows before anything points at it.", awsAuroraEndpoint),
		note(r, "Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates."),
	}
	s = append(s, swapAddress(r, "cluster")...)
	return append(s, rollbackSwap(r, "cluster")...)
}

func azureSQLDatabase(r estate.Resource) []Step {
	s := []Step{
		cmd(r, "Confirm Terraform tracks the database you are about to restore.", tfStateShow),
		cmd(r, "Read the earliest time you can restore to.", azSQLEarliest),
		cmd(r, "Restore into a new database on the same server at a time just before the damage. The time is UTC.", azSQLRestore),
		cmd(r, "Wait for the status to read Online. Check row counts and the newest rows before the application uses it.", azSQLStatus),
		note(r, "Cut over: point the connection string at the restored database, then watch error rates."),
	}
	s = append(s, swapAddress(r, "database")...)
	return append(s, rollbackSwap(r, "database")...)
}

func azurePostgres(r estate.Resource) []Step {
	s := []Step{
		cmd(r, "Confirm Terraform tracks the server you are about to restore.", tfStateShow),
		cmd(r, "Read the backup retention and the earliest restore time.", azPGBackup),
		cmd(r, "Restore to a new server at a time just before the damage. The command waits until the server exists.", azPGRestore),
		cmd(r, "Check the new server is ready and note its host name.", azPGStatus),
		note(r, "Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows."),
		note(r, "Cut over: point the application at the new host name, then watch error rates."),
	}
	s = append(s, swapAddress(r, "server")...)
	return append(s, rollbackSwap(r, "server")...)
}

func azureMySQL(r estate.Resource) []Step {
	s := []Step{
		cmd(r, "Confirm Terraform tracks the server you are about to restore.", tfStateShow),
		cmd(r, "Read the backup retention and the earliest restore time.", azMySQLBackup),
		cmd(r, "Restore to a new server at a time just before the damage. The command waits until the server exists.", azMySQLRestore),
		cmd(r, "Check the new server is ready and note its host name.", azMySQLStatus),
		note(r, "Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows."),
		note(r, "Cut over: point the application at the new host name, then watch error rates."),
	}
	s = append(s, swapAddress(r, "server")...)
	return append(s, rollbackSwap(r, "server")...)
}

func googleSQL(r estate.Resource) []Step {
	s := []Step{
		cmd(r, "Confirm Terraform tracks the instance you are about to restore.", tfStateShow),
		cmd(r, "Check that backups and point-in-time recovery are on.", gcSQLDescribe),
		cmd(r, "Clone the instance as it was just before the damage. The clone is a new instance; the live one is untouched. Needs point-in-time recovery.", gcSQLClone),
		cmd(r, "Check the clone is RUNNABLE and note its connection name. Compare its users and flags with the source, and check the data.", gcSQLStatus),
		cmd(r, "Without point-in-time recovery, list the backups.", gcSQLBackups),
		note(r, "A backup restores into an instance that already exists, so create a scratch instance first: a new one with the same database version and at least as much storage as the source."),
		cmd(r, "Restore the chosen backup into the scratch instance. This overwrites the target: never name the live instance.", gcSQLRestore),
		cmd(r, "Check the scratch instance is RUNNABLE and note its connection name. Compare its users and flags with the source, and check the data.", gcSQLScratch),
		note(r, "Cut over: point the application at the connection name of the clone, or of the scratch instance after a backup restore, then watch error rates."),
	}
	s = append(s, swapAddress(r, "instance")...)
	return append(s, rollbackSwap(r, "instance")...)
}

var storageRecipes = map[string]recipe{
	"aws_s3_bucket":           awsBucket,
	"azurerm_storage_account": azureStorage,
	"google_storage_bucket":   googleBucket,
}

func awsBucket(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Check that versioning is Enabled. If it is not, deleted and overwritten objects cannot be recovered from the bucket.", awsS3Versioning),
		cmd(r, "List the versions and delete markers of the affected keys.", awsS3Versions),
		cmd(r, "Deleted object: list its delete markers. The one to remove has your exact Key and IsLatest true. If the key has no delete marker, the object was overwritten, not deleted: use the copy step instead.", awsS3Markers),
		cmd(r, "Deleted object: remove its delete marker, and the previous version is current again. WARNING: delete-object with --version-id deletes that version permanently, with no way back. Use only the VersionId of a delete marker from the list above; the ID of an object version destroys that data.", awsS3Undelete),
		cmd(r, "Overwritten object: copy the good version over the current one. Percent-encode spaces and special characters of the key in --copy-source. Copies above 5 GiB need a multipart copy.", awsS3CopyBack),
		cmd(r, "Check the object: size, ETag and last modified.", awsS3Head),
		cmd(r, "Terraform: expect no changes. A diff on versioning or lifecycle means the code and the bucket disagree, and the next recovery may not work.", tfPlanTarget),
		note(r, "Rollback: a restore only adds a version. To undo it, copy the previous version back the same way. Do not delete versions to \"clean up\" during an incident."),
	}
}

func azureStorage(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Check that blob versioning, soft delete or point-in-time restore is on. Without any of them deleted blobs cannot be recovered.", azBlobProps),
		cmd(r, "List the blobs with deleted items, snapshots and versions included.", azBlobList),
		cmd(r, "Deleted blob, or one overwritten with versioning off: undelete it (soft delete must be on and in retention). With versioning off, an overwrite leaves a soft-deleted snapshot, which this brings back. With versioning on, it brings back only deleted versions, not the blob itself: go on to the copy.", azBlobUndelete),
		cmd(r, "Overwritten blob, or a deleted one with versioning on: copy the good version, or with versioning off the good snapshot, to the blob's own name.", azBlobCopyBack),
		cmd(r, "Check the blob: size and last modified.", azBlobShow),
		cmd(r, "Terraform: expect no changes. A diff on the blob properties means the code and the account disagree, and the next recovery may not work.", tfPlanTarget),
		note(r, "Rollback: a restore only adds a version or undeletes a blob. To undo it, copy the previous version back the same way."),
	}
}

func googleBucket(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Check versioning_enabled and the soft delete policy. Without either, deleted objects cannot be recovered.", gcsDescribe),
		cmd(r, "Overwritten object, or one deleted while versioning was on (it is then an older version, not a soft-deleted object): list its versions. The generation follows the #.", gcsVersions),
		cmd(r, "Deleted object: list soft-deleted objects.", gcsDeleted),
		cmd(r, "Restore the soft-deleted object at the chosen generation.", gcsRestore),
		cmd(r, "Overwritten object, or one deleted while versioning was on: copy the good generation to the object's own name.", gcsCopyBack),
		cmd(r, "Check the object: size, generation and update time.", gcsObjectLs),
		cmd(r, "Terraform: expect no changes. A diff on versioning or soft delete means the code and the bucket disagree, and the next recovery may not work.", tfPlanTarget),
		note(r, "Rollback: a restore only adds a generation. To undo it, copy the previous generation back the same way."),
	}
}

// restoreSetting is a setting a restore does not copy from the live database
// and that the code holds in a resource of its own: the resource type, the
// placeholder its value fills and the attribute that value is.
type restoreSetting struct {
	typ, placeholder, attribute, noun string
}

var restoreSettings = map[string][]restoreSetting{
	"aws_db_instance": {
		{"aws_db_subnet_group", "<DB_SUBNET_GROUP>", "name", "DB subnet group"},
		{"aws_security_group", "<SECURITY_GROUP_IDS>", "id", "security group"},
		{"aws_db_parameter_group", "<DB_PARAMETER_GROUP>", "name", "DB parameter group"},
	},
	"aws_rds_cluster": {
		{"aws_db_subnet_group", "<DB_SUBNET_GROUP>", "name", "DB subnet group"},
		{"aws_security_group", "<SECURITY_GROUP_IDS>", "id", "security group"},
		{"aws_rds_cluster_parameter_group", "<DB_CLUSTER_PARAMETER_GROUP>", "name", "DB cluster parameter group"},
	},
}

// withRestoreSettings adds, after the first step, one step per subnet group,
// security group and parameter group that the environment's code declares next
// to the database (in its module, or in its root when it is not in a module),
// telling the operator to read the value from the state of that resource. A
// group the database references is preferred over the others in the module.
// Nothing is added for a database whose groups the code does not declare, or
// whose type has no such settings.
func withRestoreSettings(r estate.Resource, steps []Step, idx index) []Step {
	var extra []Step
	for _, set := range restoreSettings[r.Type] {
		group := groupsNextTo(r, set.typ, idx)
		for _, g := range group.found {
			text := "Read the " + set.noun + " the database uses: its " + set.attribute + " is the value of " + set.placeholder + " in the restore commands below."
			if set.typ == "aws_security_group" {
				text = "Read the id of this security group; it goes in " + set.placeholder + " in the restore commands below, with the ids of any other security groups the database uses."
			}
			switch {
			case group.referenced:
			case len(group.found) > 1:
				text += " Its module or root declares " + strconv.Itoa(len(group.found)) + " of these and the code does not show which the database uses: take the one it is configured with."
			default:
				text += " It is the only one declared beside the database, but the code does not show the database using it: check that it is the one in use."
			}
			extra = append(extra, Step{Text: text, Address: g.Address, Command: fill(tfStateShow, g)})
		}
	}
	if len(extra) == 0 || len(steps) == 0 {
		return steps
	}
	out := append([]Step(nil), steps[:1]...)
	out = append(out, extra...)
	return append(out, steps[1:]...)
}

type nearbyGroups struct {
	found      []estate.Resource
	referenced bool // found holds only the resources the database references
}

// groupsNextTo returns the resources of type typ in the same module and root
// as r, sorted by address, or, when r references some of them,
// only those.
func groupsNextTo(r estate.Resource, typ string, idx index) nearbyGroups {
	near := idx.places[place{typ, r.Module, r.Root}]
	var referenced []estate.Resource
	for _, c := range near {
		if idx.uses[edge{r.Address, c.Address}] {
			referenced = append(referenced, c)
		}
	}
	if len(referenced) > 0 {
		return nearbyGroups{found: referenced, referenced: true}
	}
	return nearbyGroups{found: near}
}
