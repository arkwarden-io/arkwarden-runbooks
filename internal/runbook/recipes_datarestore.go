// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import "github.com/arkwarden-io/arkwarden-runbooks/internal/estate"

// dataRecipes restore the data stores that are neither managed SQL databases
// nor object storage. Each restores into something new.
var dataRecipes = map[string]recipe{
	"aws_dynamodb_table":                dynamoTable,
	"aws_docdb_cluster":                 documentCluster("DocumentDB", awsDocDBDescribe, awsDocDBSnapshot, awsDocDBRestorePITR, awsDocDBSnapshots, awsDocDBRestoreSnapshot, awsDocDBParameters, awsDocDBInstance, awsDocDBWait, awsDocDBStatus),
	"aws_neptune_cluster":               documentCluster("Neptune", awsNeptuneDescribe, awsNeptuneSnapshot, awsNeptuneRestorePITR, awsNeptuneSnapshots, awsNeptuneRestoreSnapshot, "", awsNeptuneInstance, awsNeptuneWait, awsNeptuneStatus),
	"aws_redshift_cluster":              redshiftCluster,
	"aws_elasticache_replication_group": cacheGroup,
	"aws_elasticache_cluster":           cacheCluster,
	"aws_opensearch_domain":             searchDomain,
	"aws_ebs_volume":                    ebsVolume,
	"aws_efs_file_system":               efsFileSystem,

	"azurerm_cosmosdb_account":       cosmosAccount,
	"azurerm_managed_disk":           managedDisk,
	"azurerm_mssql_managed_instance": managedInstance,
	"azurerm_redis_cache":            azureRedis,

	"google_alloydb_cluster":    alloyCluster,
	"google_bigquery_dataset":   bigqueryDataset,
	"google_bigtable_instance":  bigtableInstance,
	"google_compute_disk":       persistentDisk,
	"google_filestore_instance": filestoreInstance,
	"google_firestore_database": firestoreDatabase,
	"google_redis_instance":     memorystoreRedis,
	"google_spanner_instance":   spannerInstance,
}

const (
	trackingCheck = "Confirm Terraform tracks the resource you are about to restore."
	cutOver       = "Cut over: point the application at the restored copy, then watch error rates."
)

// restoreInto frames a restore: the tracking check, the restore lines, the cut
// over, the move of the Terraform address and the way back.
func restoreInto(r estate.Resource, noun string, lines ...st) []Step {
	s := stepsFor(r, append([]st{{trackingCheck, tfStateShow}}, lines...)...)
	s = append(s, note(r, cutOver))
	s = append(s, swapAddress(r, noun)...)
	return append(s, rollbackSwap(r, noun)...)
}

// restoreBeside frames a restore that adds data next to the live data, so the
// Terraform address does not move.
func restoreBeside(r estate.Resource, back string, lines ...st) []Step {
	s := stepsFor(r, append([]st{{trackingCheck, tfStateShow}}, lines...)...)
	return append(s, stepsFor(r,
		st{cutOver, ""},
		st{"Terraform: expect no changes. A diff means the restore touched something the code manages.", tfPlanTarget},
		st{"Rollback: " + back, ""},
	)...)
}

func dynamoTable(r estate.Resource) []Step {
	return restoreInto(r, "table",
		st{"Check point-in-time recovery and note the earliest and latest restorable times.", awsDDBPITR},
		st{"Back up the live table as it is now, so nothing is lost if the restore goes wrong.", awsDDBBackup},
		st{"Point-in-time recovery on: restore to a new table at a time just before the damage.", awsDDBRestorePITR},
		st{"Without it, list the backups.", awsDDBBackups},
		st{"Restore the chosen backup to a new table.", awsDDBRestoreBackup},
		st{"Wait until the new table exists.", awsDDBWait},
		st{"Check it is ACTIVE and compare items. A restore does not copy auto scaling, alarms, tags, streams, time to live, point-in-time recovery or policies: set them again, in the code where the code has them.", awsDDBStatus},
	)
}

// documentCluster is the restore of a cluster-based database of one AWS
// service, whose commands are alike but for the service name.
func documentCluster(service, describe, snapshot, pitr, list, fromSnapshot, parameters, instance, wait, status string) recipe {
	return func(r estate.Resource) []Step {
		lines := []st{
			{"Check the " + service + " cluster's backups and note the latest restorable time, the subnet group and the parameter group.", describe},
			{"Back up the live cluster with a snapshot, so nothing is lost if the restore goes wrong.", snapshot},
			{"Restore to a new cluster at a time just before the damage.", pitr},
			{"To restore a snapshot instead, list them.", list},
			{"Restore the chosen snapshot to a new cluster.", fromSnapshot},
			{"Wait for the new cluster: repeat until it reads available. An instance cannot be added before.", status},
		}
		if parameters != "" {
			lines = append(lines, st{"After a restore to a point in time, set the parameter group: that restore gives the new cluster the default one.", parameters})
		}
		return restoreInto(r, "cluster", append(lines,
			st{"Add an instance: a restored cluster has none.", instance},
			st{"Wait until the instance is available.", wait},
			st{"Get the endpoint, then check the data.", status},
		)...)
	}
}

func redshiftCluster(r estate.Resource) []Step {
	return restoreInto(r, "cluster",
		st{"List the snapshots and pick the last one before the damage.", awsRedshiftSnapshots},
		st{"Back up the live cluster with a manual snapshot.", awsRedshiftSnapshot},
		st{"Wait until it is available.", awsRedshiftSnapshotWait},
		st{"Restore the chosen snapshot to a new cluster, in the same network and with the same parameter group.", awsRedshiftRestore},
		st{"Wait until the restore finishes.", awsRedshiftWait},
		st{"Check it is available, note the endpoint and compare row counts.", awsRedshiftStatus},
	)
}

func cacheGroup(r estate.Resource) []Step {
	return restoreInto(r, "replication group",
		st{"List the snapshots. Memcached has none, so there is nothing to restore there.", awsCacheGroupSnapshots},
		st{"Back up the live replication group with a snapshot.", awsCacheGroupSnapshot},
		st{"Create a new replication group from the chosen snapshot, in the same subnet group, security groups and parameter group. Before you run it, add an option for each other setting the code gives the live one: a restore may not carry it over, and encryption at rest cannot be changed afterwards. Look for in-transit and at-rest encryption and their KMS key, the AUTH token or user groups, replicas, automatic failover (cluster mode needs it), Multi-AZ, automatic backups, log delivery and tags.", awsCacheGroupRestore},
		st{"Wait until it is available.", awsCacheGroupWait},
		st{"Note its endpoint and check the keys you expect are there.", awsCacheGroupStatus},
	)
}

func cacheCluster(r estate.Resource) []Step {
	return restoreInto(r, "cache cluster",
		st{"List the snapshots. Only Redis and Valkey have them: a Memcached cluster cannot be restored, only rebuilt and refilled.", awsCacheSnapshots},
		st{"Back up the live cluster with a snapshot.", awsCacheSnapshot},
		st{"Create a new cluster from the chosen snapshot, in the same subnet group, security groups and parameter group. Before you run it, add an option for each other setting the code gives the live one: a restore may not carry it over. Look for in-transit encryption, the AUTH token, automatic backups, log delivery and tags.", awsCacheRestore},
		st{"Wait until it is available.", awsCacheWait},
		st{"Note its endpoint and check the keys you expect are there.", awsCacheStatus},
	)
}

func searchDomain(r estate.Resource) []Step {
	return restoreBeside(r, "delete the restored indices by their new names. The originals were not changed.",
		st{"Note the domain's version and endpoint.", awsSearchDescribe},
		st{"Back up first: take a manual snapshot into your own repository (`PUT _snapshot/<repository>/<name>`), sent as a signed request. If no repository is registered, register one before you need it.", ""},
		st{"List the automated snapshots with `GET _snapshot/cs-automated/_all`. An encrypted domain uses `cs-automated-enc`. Send it from OpenSearch Dashboards or as a signed request.", ""},
		st{"Restore only the damaged indices under new names: `POST _snapshot/cs-automated/<name>/_restore` with `indices`, `rename_pattern` and `rename_replacement`.", ""},
		st{"Check document counts, then move the index alias to the restored index.", ""},
	)
}

func ebsVolume(r estate.Resource) []Step {
	return restoreInto(r, "volume",
		st{"Note the zone, type, size, IOPS, throughput and which instance and device the volume is attached to.", awsVolumeDescribe},
		st{"Back up the live volume with a snapshot.", awsVolumeSnapshot},
		st{"Wait until the snapshot is complete. <SAFETY_SNAPSHOT_ID> here is the ID the last command returned.", awsVolumeSnapshotWait},
		st{"List the snapshots and pick the last good one.", awsVolumeSnapshots},
		st{"Create a new volume from it in the same zone. io1 and io2 need --iops. gp3 gets the default IOPS and throughput unless you give --iops and --throughput.", awsVolumeCreate},
		st{"Wait until it is available.", awsVolumeWait},
		st{"Stop writes to the old volume first (unmount it or stop the instance), then detach it. The volume itself stays.", awsVolumeDetach},
		st{"Wait until the old volume is detached. Detaching takes a moment, and the device is in use until then.", awsVolumeDetachWait},
		st{"Attach the new volume on the same device, mount it and check the files.", awsVolumeAttach},
		st{"Rollback: stop writes to the new volume first, then detach it. It stays, with whatever was written to it.", awsVolumeDetachNew},
		st{"Rollback: wait until the new volume is detached.", awsVolumeWait},
		st{"Rollback: attach the old volume again.", awsVolumeReattach},
	)
}

func efsFileSystem(r estate.Resource) []Step {
	return restoreInto(r, "file system",
		st{"List the recovery points AWS Backup holds. None means there is no backup to restore from.", awsEFSPoints},
		st{"Back up the file system as it is now.", awsEFSBackup},
		st{"Check that job completes.", awsEFSBackupStatus},
		st{"Read the restore metadata of the chosen recovery point. Save it to a file and set it to restore to a new file system.", awsEFSMetadata},
		st{"Start the restore.", awsEFSRestore},
		st{"Check it completes and note the new file system ID.", awsEFSRestoreStatus},
		st{"Create mount targets for the new file system as the code does for the old one, mount it and check the files.", ""},
	)
}

func cosmosAccount(r estate.Resource) []Step {
	return restoreInto(r, "account",
		st{"Read the backup policy. Continuous backup can be restored by these commands. Periodic backup cannot: open a support request with Microsoft instead.", azCosmosShow},
		st{"Check the account is listed as restorable and note its earliest restore time. Continuous backup is the safety copy: the live account is not changed.", azCosmosRestorable},
		st{"Restore into a new account at a time just before the damage. It is open to the public network unless you add --public-network-access Disabled: add it if the live account is closed to it.", azCosmosRestore},
		st{"Check it has finished. It has new keys and one region. Firewall and virtual network rules, private endpoints, role assignments, stored procedures, triggers and functions are not restored: set them again.", azCosmosStatus},
	)
}

func managedDisk(r estate.Resource) []Step {
	return restoreInto(r, "disk",
		st{"Note the SKU, size, zone and the virtual machine the disk is attached to.", azDiskShow},
		st{"Back up the live disk with a snapshot.", azDiskSnapshot},
		st{"List the snapshots and pick the last good one.", azDiskSnapshots},
		st{"Create a new disk from it, with the SKU, location and zone of the old one. Leave out --zone when the old disk has none.", azDiskCreate},
		st{"Stop writes to the old disk first, then detach it. An operating system disk cannot be detached: swap it on the virtual machine instead.", azDiskDetach},
		st{"Attach the new disk, mount it and check the files.", azDiskAttach},
		st{"Rollback: stop writes to the new disk first, then detach it. It stays, with whatever was written to it.", azDiskDetachNew},
		st{"Rollback: attach the old disk again.", azDiskReattach},
	)
}

func managedInstance(r estate.Resource) []Step {
	return restoreBeside(r, "point the application back at the old database. It was not changed.",
		st{"List the databases on the instance.", azMIDatabases},
		st{"Restore the database under a new name, at a time just before the damage. The automated backups stay as they are.", azMIRestore},
		st{"Wait for the status to read Online. Check row counts and the newest rows.", azMIStatus},
	)
}

func azureRedis(r estate.Resource) []Step {
	return restoreInto(r, "cache",
		st{"Note the SKU. Export and import need the Premium tier.", azRedisShow},
		st{"Back up: export the live cache to blob storage. The cache's managed identity needs access to the container.", azRedisExport},
		st{"Create a new cache with the same settings as the code gives the old one. Then import the last good export into it. An import overwrites its target: never name the live cache.", azRedisImport},
		st{"Check it has finished, note the host name and check the keys you expect.", azRedisStatus},
	)
}

func alloyCluster(r estate.Resource) []Step {
	return restoreInto(r, "cluster",
		st{"List the backups.", gcAlloyBackups},
		st{"Back up the live cluster now.", gcAlloyBackup},
		st{"Restore to a new cluster at a time just before the damage. This needs continuous backup.", gcAlloyRestorePITR},
		st{"Without continuous backup, restore a backup instead.", gcAlloyRestoreBackup},
		st{"Add a primary instance: a restored cluster has none.", gcAlloyInstance},
		st{"Check it is READY, note the address and check the data.", gcAlloyStatus},
	)
}

func bigqueryDataset(r estate.Resource) []Step {
	return restoreBeside(r, "delete the restored tables. The live tables were not changed.",
		st{"List the tables of the dataset.", bqList},
		st{"Back up the damaged table with a table snapshot.", bqSnapshot},
		st{"Copy the table as it was before the damage into a new table. Time travel reaches back seven days at most.", bqRestore},
		st{"Check the schema and row count of the restored table.", bqShow},
		st{"A deleted dataset comes back with the SQL statement `UNDROP SCHEMA`, inside the time travel window.", ""},
	)
}

func bigtableInstance(r estate.Resource) []Step {
	return restoreBeside(r, "delete the restored table. The live table was not changed.",
		st{"List the backups.", gcBigtableBackups},
		st{"Back up the live table now.", gcBigtableBackup},
		st{"Restore the chosen backup into a new table.", gcBigtableRestore},
		st{"Check the table and its column families, then read sample rows.", gcBigtableStatus},
	)
}

func persistentDisk(r estate.Resource) []Step {
	return restoreInto(r, "disk",
		st{"Note the type, size and the instances that use the disk.", gcDiskDescribe},
		st{"Back up the live disk with a snapshot.", gcDiskSnapshot},
		st{"List the snapshots and pick the last good one.", gcDiskSnapshots},
		st{"Create a new disk from it of the same type and in the same zone; without --type it gets a standard disk. Here <SNAPSHOT_ID> is the snapshot's name.", gcDiskCreate},
		st{"Stop writes to the old disk first, then detach it. A boot disk needs the instance stopped. The disk itself stays.", gcDiskDetach},
		st{"Attach the new disk, mount it and check the files.", gcDiskAttach},
		st{"Rollback: stop writes to the new disk first, then detach it. It stays, with whatever was written to it.", gcDiskDetachNew},
		st{"Rollback: attach the old disk again.", gcDiskReattach},
	)
}

func filestoreInstance(r estate.Resource) []Step {
	return restoreInto(r, "instance",
		st{"List the backups.", gcFileBackups},
		st{"Back up the live file share now.", gcFileBackup},
		st{"Create a new instance from the chosen backup. The live share is not overwritten.", gcFileRestore},
		st{"Check it is READY, note its address, mount it and check the files.", gcFileStatus},
	)
}

func firestoreDatabase(r estate.Resource) []Step {
	return restoreInto(r, "database",
		st{"Check point-in-time recovery and delete protection.", gcFirestoreDescribe},
		st{"Back up the live database with an export. It is billed as reads.", gcFirestoreExport},
		st{"Point-in-time recovery on: clone the database as it was just before the damage into a new one. The time is a whole minute.", gcFirestoreClone},
		st{"Otherwise list the scheduled backups.", gcFirestoreBackups},
		st{"Restore the chosen backup into a new database. <BACKUP_ID> is its full name from the list.", gcFirestoreRestore},
		st{"Check the new database exists, then compare documents. Security rules and time-to-live policies do not come with it: set them again.", gcFirestoreStatus},
	)
}

func memorystoreRedis(r estate.Resource) []Step {
	return restoreInto(r, "instance",
		st{"Note the tier, size, version, network, AUTH and in-transit encryption.", gcRedisDescribe},
		st{"Back up: export the live data to a bucket, under a new file name.", gcRedisExport},
		st{"Create a new instance for the restored data, on the same network. Turn AUTH and in-transit encryption on if the old one has them: they are off unless asked for.", gcRedisCreate},
		st{"Import the last good export into it. Here <DUMP_FILE> is that older export. An import overwrites its target: never name the live instance.", gcRedisImport},
		st{"Check it is READY, note the host and check the keys you expect.", gcRedisStatus},
	)
}

func spannerInstance(r estate.Resource) []Step {
	return restoreBeside(r, "point the application back at the old database. It was not changed.",
		st{"List the backups of the instance's databases.", gcSpannerBackups},
		st{"Back up the damaged database now.", gcSpannerBackup},
		st{"Restore the chosen backup into a new database on the same instance.", gcSpannerRestore},
		st{"Check it is READY, then compare row counts.", gcSpannerStatus},
	)
}
