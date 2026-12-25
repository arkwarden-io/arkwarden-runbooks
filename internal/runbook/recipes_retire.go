// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// retireRecipes hold only the backup of each type: withContext adds what
// comes before it and retireEnding what comes after. A line that starts "Back
// up" is the backup step the change must follow.
var retireRecipes = map[string]recipe{
	"aws_db_instance": fixed(
		st{"Back up: take a last snapshot. A manual snapshot outlives the instance.", awsRDSFinal},
		st{"Wait until it is available.", awsRDSFinalWait},
		st{"An RDS or Aurora destroy fails unless the state holds `skip_final_snapshot = true` or a `final_snapshot_identifier`: to destroy it, apply that change on its own first.", ""},
	),
	"aws_rds_cluster": fixed(
		st{"Back up: take a last cluster snapshot. A manual snapshot outlives the cluster.", awsAuroraFinal},
		st{"Wait until it is available.", awsAuroraFinalWait},
		st{"An RDS or Aurora destroy fails unless the state holds `skip_final_snapshot = true` or a `final_snapshot_identifier`: to destroy it, apply that change on its own first.", ""},
	),
	"azurerm_mssql_database": fixed(
		st{"Back up: copy the database to a server that stays. Automated backups of a deleted server are lost.", azSQLCopy},
	),
	"azurerm_postgresql_flexible_server": fixed(
		st{"Back up: dump each database to a file, from a machine that can reach the server. The server's own backups do not outlive it for long.", pgDump},
	),
	"azurerm_mysql_flexible_server": fixed(
		st{"Back up: dump each database to a file, from a machine that can reach the server. The server's own backups do not outlive it for long.", mysqlDump},
	),
	"google_sql_database_instance": fixed(
		st{"Back up: export each database to a bucket that stays. The instance's service account needs write access to it.", gcSQLExport},
	),

	"aws_s3_bucket": fixed(
		st{"Back up: copy the current objects. Older versions are not copied by this.", awsS3Sync},
		st{"A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.", ""},
	),
	"azurerm_storage_account": fixed(
		st{"Back up: download the blobs, container by container. Queues, tables and file shares need their own copy.", azBlobDownloadAll},
	),
	"google_storage_bucket": fixed(
		st{"Back up: copy the current objects. Older generations are not copied by this.", gcsDownloadAll},
		st{"A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.", ""},
	),

	"aws_dynamodb_table": fixed(
		st{"Back up: take an on-demand backup. It outlives the table.", awsDDBBackup},
		st{"Check it is AVAILABLE.", awsDDBBackups},
	),
	"aws_docdb_cluster": fixed(
		st{"Back up: take a last cluster snapshot.", awsDocDBSnapshot},
		st{"Check it is available.", awsDocDBSnapshots},
	),
	"aws_neptune_cluster": fixed(
		st{"Back up: take a last cluster snapshot.", awsNeptuneSnapshot},
		st{"Check it is available.", awsNeptuneSnapshots},
	),
	"aws_redshift_cluster": fixed(
		st{"Back up: take a last manual snapshot.", awsRedshiftSnapshot},
		st{"Wait until it is available.", awsRedshiftSnapshotWait},
	),
	"aws_elasticache_replication_group": fixed(
		st{"Back up: take a snapshot. Memcached has none.", awsCacheGroupSnapshot},
		st{"Check it is available.", awsCacheGroupSnapshots},
	),
	"aws_elasticache_cluster": fixed(
		st{"Back up: take a snapshot. Memcached has none.", awsCacheSnapshot},
		st{"Check it is available.", awsCacheSnapshots},
	),
	"aws_opensearch_domain": fixed(
		st{"Back up: take a manual snapshot into your own repository (`PUT _snapshot/<repository>/<name>`), sent as a signed request, and check it succeeded. Automated snapshots are deleted with the domain.", ""},
		st{"Note the version and endpoint.", awsSearchDescribe},
	),
	"aws_ebs_volume": fixed(
		st{"Back up: take a last snapshot.", awsVolumeSnapshot},
		st{"Wait until it is complete. <SAFETY_SNAPSHOT_ID> here is the ID the last command returned.", awsVolumeSnapshotWait},
	),
	"aws_efs_file_system": fixed(
		st{"Back up: start an AWS Backup job.", awsEFSBackup},
		st{"Check it completes.", awsEFSBackupStatus},
	),

	"azurerm_cosmosdb_account": fixed(
		st{"Back up: check continuous backup is on. A deleted account can be restored only then. With periodic backup, export the data first.", azCosmosShow},
		st{"Note the earliest restore time.", azCosmosRestorable},
	),
	"azurerm_managed_disk": fixed(
		st{"Back up: take a last snapshot.", azDiskSnapshot},
		st{"Check it is listed.", azDiskSnapshots},
	),
	"azurerm_mssql_managed_instance": fixed(
		st{"List the databases to back up.", azMIDatabases},
		st{"Back up each one to blob storage with the T-SQL statement `BACKUP DATABASE`, using `WITH COPY_ONLY`, and check the file restores. It does not work for a database encrypted with a service-managed key.", ""},
	),
	"azurerm_redis_cache": fixed(
		st{"Back up: export the data to blob storage. This needs the Premium tier; without it, the data cannot be saved.", azRedisExport},
	),

	"google_alloydb_cluster": fixed(
		st{"Back up: take an on-demand backup. It outlives the cluster.", gcAlloyBackup},
		st{"Check it is READY.", gcAlloyBackups},
	),
	"google_bigquery_dataset": fixed(
		st{"List the tables to keep.", bqList},
		st{"Back up: copy each table to a dataset that stays.", bqCopyOut},
	),
	"google_bigtable_instance": fixed(
		st{"Back up: take a backup of each table.", gcBigtableBackup},
		st{"Copy each backup to another instance, then delete the original: an instance that holds backups cannot be deleted.", gcBigtableCopy},
	),
	"google_compute_disk": fixed(
		st{"Back up: take a last snapshot.", gcDiskSnapshot},
		st{"Check it is READY.", gcDiskSnapshots},
	),
	"google_filestore_instance": fixed(
		st{"Back up: take a last backup of each share.", gcFileBackup},
		st{"Check it is READY.", gcFileBackups},
	),
	"google_firestore_database": fixed(
		st{"Back up: export the database to a bucket that stays.", gcFirestoreExport},
	),
	"google_redis_instance": fixed(
		st{"Back up: export the data to a bucket that stays.", gcRedisExport},
	),
	"google_spanner_instance": fixed(
		st{"Back up: take a backup of each database.", gcSpannerBackup},
		st{"Copy each backup to another instance: an instance cannot be deleted while it holds backups.", gcSpannerCopy},
	),

	"aws_ecs_service": fixed(
		st{"Back up: save the service's settings.", awsECSExport},
	),
	"aws_lambda_function": fixed(
		st{"Back up: save the settings and the link to the code. The link expires within minutes: download the package now.", awsLambdaExport},
	),
	"aws_autoscaling_group": fixed(
		st{"Back up: save the group's settings. Data on its instances is lost with them.", awsASGExport},
	),
	"aws_instance": fixed(
		st{"Back up: make an image. It snapshots the attached volumes and reboots the instance.", awsEC2Image},
		st{"Wait until it is available.", awsEC2ImageWait},
	),
	"azurerm_linux_virtual_machine":   azureVMBackup,
	"azurerm_windows_virtual_machine": azureVMBackup,
	"azurerm_linux_web_app":           azureWebBackup,
	"azurerm_windows_web_app":         azureWebBackup,
	"azurerm_linux_function_app":      azureFuncBackup,
	"azurerm_windows_function_app":    azureFuncBackup,
	"azurerm_container_app": fixed(
		st{"Back up: save the app's settings.", azContainerExport},
	),
	"google_compute_instance": fixed(
		st{"Back up: make a machine image of the instance and its disks.", gcVMImage},
	),
	"google_cloud_run_service":    cloudRunBackup,
	"google_cloud_run_v2_service": cloudRunBackup,
}

var (
	azureVMBackup = fixed(
		st{"List the disks of the machine.", azVMDisks},
		st{"Back up: snapshot each disk in the list.", azDiskSnapshot},
	)
	azureWebBackup = fixed(
		st{"Back up: save the app's configuration. Check that its code can be deployed again from the pipeline.", azWebExport},
		st{"Back up: save the app settings, which the command above leaves out.", azWebSettings},
		st{"Back up: save the connection strings.", azWebConnections},
	)
	azureFuncBackup = fixed(
		st{"Back up: save the app's configuration. Check that its code can be deployed again from the pipeline.", azFuncExport},
		st{"Back up: save the app settings, which the command above leaves out.", azFuncSettings},
		st{"Back up: save the connection strings.", azFuncConnections},
	)
	cloudRunBackup = fixed(
		st{"Back up: save the service's definition.", gcRunExport},
	)
)

// retireEnding is the choice between keeping and destroying, and the change.
func retireEnding(r estate.Resource) []Step {
	return stepsFor(r,
		st{"Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).", ""},
		st{"Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.", ""},
		st{"Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.", tfPlanOut},
		st{"Apply exactly that plan. A destroy cannot be undone.", tfApplyPlan},
		st{"Check the address is no longer listed.", tfStateList},
		st{"Check nothing else is left to change: exit code 0.", tfPlanExitcode},
		st{"Rollback after keeping it: restore the block, remove the `removed` block and import it. <IMPORT_ID> is its identifier.", tfImport},
		st{"Rollback after destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.", ""},
	)
}
