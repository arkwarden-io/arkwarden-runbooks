# Restore a data store

Restore into a new copy from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live data is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_alloydb_cluster.dr`
- `google_alloydb_cluster.x`
- `google_bigquery_dataset.x`
- `google_bigtable_instance.x`
- `google_compute_disk.x`
- `google_filestore_instance.x`
- `google_firestore_database.x`
- `google_redis_instance.x`
- `google_spanner_instance.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: The live data store keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy. Swapping a disk or volume needs writes to it stopped.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read and write the state; read the root module's resources through its providers
- Google Cloud: `alloydb.backups.create`, `alloydb.backups.list`, `alloydb.clusters.create`, `alloydb.instances.create`, `alloydb.instances.get`, `bigquery.jobs.create`, `bigquery.tables.createSnapshot`, `bigquery.tables.create`, `bigquery.tables.getData`, `bigquery.tables.get`, `bigquery.tables.list`, `bigtable.backups.create`, `bigtable.backups.list`, `bigtable.backups.restore`, `bigtable.tables.create`, `bigtable.tables.get`, `bigtable.tables.readRows`, `compute.disks.createSnapshot`, `compute.disks.create`, `compute.disks.get`, `compute.disks.use`, `compute.instances.attachDisk`, `compute.instances.detachDisk`, `compute.snapshots.create`, `compute.snapshots.list`, `compute.snapshots.useReadOnly`, `compute.zoneOperations.get`, `datastore.backups.list`, `datastore.backups.restoreDatabase`, `datastore.databases.clone`, `datastore.databases.export`, `datastore.databases.getMetadata`, `file.backups.create`, `file.backups.list`, `file.instances.create`, `file.instances.get`, `file.operations.get`, `redis.instances.create`, `redis.instances.export`, `redis.instances.get`, `redis.instances.import`, `redis.operations.get`, `spanner.backups.create`, `spanner.backups.list`, `spanner.backups.restoreDatabase`, `spanner.databases.createBackup`, `spanner.databases.create`, `spanner.databases.get`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ALLOYDB_CLUSTER_ID>` | ID of the live AlloyDB cluster. |
| `<ALLOYDB_INSTANCE_ID>` | ID for the primary instance of the restored cluster. |
| `<BACKUP_ID>` | ID of the backup to restore from, from the backup list. |
| `<BIGTABLE_CLUSTER_ID>` | ID of the Bigtable cluster. |
| `<BIGTABLE_INSTANCE_ID>` | ID of the Bigtable instance. |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<CAPACITY>` | Size of the file share, with its unit, such as 1TB. |
| `<CPU_COUNT>` | Number of vCPUs of the primary instance, the same as the live one. |
| `<DATABASE_ID>` | ID of the database. |
| `<DATABASE_RESOURCE_NAME>` | Full name of the live database: projects/, the project ID, /databases/ and the database ID. |
| `<DATASET_ID>` | ID of the dataset. |
| `<DISK_NAME>` | Name of the live disk. |
| `<DISK_TYPE>` | Type of the old disk, such as pd-ssd or pd-balanced, from the first look at it. |
| `<DUMP_FILE>` | Name of the dump file. It must not exist yet. |
| `<EXPORT_PREFIX>` | Name prefix for the exported files. |
| `<FILESTORE_INSTANCE_ID>` | ID of the live file server instance. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<NEW_DISK_NAME>` | Name for the restored disk. It must not exist yet. |
| `<REDIS_NAME>` | Name of the live Redis instance. |
| `<RESTORED_CLUSTER_ID>` | ID for the restored cluster. It must not exist yet. |
| `<RESTORED_DATABASE_ID>` | ID for the restored database. It must not exist yet. |
| `<RESTORED_FILESTORE_ID>` | ID for the restored file server instance. It must not exist yet. |
| `<RESTORED_REDIS_NAME>` | Name of the new Redis instance the data is loaded into. Never the live one: an import overwrites it. |
| `<RESTORED_TABLE_ID>` | ID for the restored table. It must not exist yet. |
| `<RESTORE_TIME_MS>` | Time to restore to, in milliseconds since 1970, inside the time travel window. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<RETENTION>` | How long to keep the backup, such as 30d. |
| `<SAFETY_SNAPSHOT_ID>` | Name for the backup you take before changing anything. It must not exist yet. |
| `<SHARE_NAME>` | Name of the file share. |
| `<SIZE_GB>` | Memory in GiB, the same as the live instance. |
| `<SNAPSHOT_ID>` | Snapshot to restore from, taken from the snapshot list. |
| `<SNAPSHOT_TABLE_ID>` | Name for the table snapshot. It must not exist yet. |
| `<SPANNER_INSTANCE_ID>` | ID of the Spanner instance. |
| `<TABLE_ID>` | ID of the table. |
| `<TIER>` | Service tier, the same as the live instance, spelled as the create command takes it: such as basic-hdd for Filestore BASIC_HDD, or basic or standard for Memorystore (standard is STANDARD_HA). |
| `<VM_NAME>` | Name of the virtual machine. |
| `<VPC_NETWORK>` | Name of the VPC network the live resource is in. |
| `<ZONE>` | Zone of the resource, such as europe-west2-a. |

## Steps

1. `google_alloydb_cluster.dr`: *Read.* Confirm Terraform tracks the resource you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show google_alloydb_cluster.dr
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `google_alloydb_cluster.dr`: *Read.* List the backups.

   ```sh
   gcloud alloydb backups list --region europe-west1 --project acme-prod-1234
   ```

   Expected: The backups with their state and time.

3. `google_alloydb_cluster.dr`: *Change.* Back up the live cluster now.

   ```sh
   gcloud alloydb backups create <SAFETY_SNAPSHOT_ID> --cluster <ALLOYDB_CLUSTER_ID> --region europe-west1 --project acme-prod-1234
   ```

   Expected: The backup is created without an error.

4. `google_alloydb_cluster.dr`: *Change.* Restore to a new cluster at a time just before the damage. This needs continuous backup.

   ```sh
   gcloud alloydb clusters restore <RESTORED_CLUSTER_ID> --source-cluster <ALLOYDB_CLUSTER_ID> --point-in-time <RESTORE_TIME_UTC> --network <VPC_NETWORK> --region europe-west1 --project acme-prod-1234
   ```

   Expected: The new cluster is created without an error.

5. `google_alloydb_cluster.dr`: *Change.* Without continuous backup, restore a backup instead.

   ```sh
   gcloud alloydb clusters restore <RESTORED_CLUSTER_ID> --backup <BACKUP_ID> --network <VPC_NETWORK> --region europe-west1 --project acme-prod-1234
   ```

   Expected: The new cluster is created without an error.

6. `google_alloydb_cluster.dr`: *Change.* Add a primary instance: a restored cluster has none.

   ```sh
   gcloud alloydb instances create <ALLOYDB_INSTANCE_ID> --cluster <RESTORED_CLUSTER_ID> --instance-type PRIMARY --cpu-count <CPU_COUNT> --region europe-west1 --project acme-prod-1234
   ```

   Expected: The instance is created without an error.

7. `google_alloydb_cluster.dr`: *Read.* Check it is READY, note the address and check the data.

   ```sh
   gcloud alloydb instances describe <ALLOYDB_INSTANCE_ID> --cluster <RESTORED_CLUSTER_ID> --region europe-west1 --project acme-prod-1234 --format="value(state,ipAddress)"
   ```

   Expected: READY and an IP address.

8. `google_alloydb_cluster.dr`: Cut over: point the application at the restored copy, then watch error rates.

9. `google_alloydb_cluster.dr`: *Change.* Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

   ```sh
   terraform -chdir=envs/prod state rm google_alloydb_cluster.dr
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

10. `google_alloydb_cluster.dr`: *Change.* Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_alloydb_cluster.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

11. `google_alloydb_cluster.dr`: Change the name in the code to the restored one, and any setting the restore changed.

12. `google_alloydb_cluster.dr`: *Read.* Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=google_alloydb_cluster.dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

13. `google_alloydb_cluster.dr`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

14. `google_alloydb_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_alloydb_cluster.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

15. `google_alloydb_cluster.x`: *Read.* List the backups.

    ```sh
    gcloud alloydb backups list --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backups with their state and time.

16. `google_alloydb_cluster.x`: *Change.* Back up the live cluster now.

    ```sh
    gcloud alloydb backups create <SAFETY_SNAPSHOT_ID> --cluster <ALLOYDB_CLUSTER_ID> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backup is created without an error.

17. `google_alloydb_cluster.x`: *Change.* Restore to a new cluster at a time just before the damage. This needs continuous backup.

    ```sh
    gcloud alloydb clusters restore <RESTORED_CLUSTER_ID> --source-cluster <ALLOYDB_CLUSTER_ID> --point-in-time <RESTORE_TIME_UTC> --network <VPC_NETWORK> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The new cluster is created without an error.

18. `google_alloydb_cluster.x`: *Change.* Without continuous backup, restore a backup instead.

    ```sh
    gcloud alloydb clusters restore <RESTORED_CLUSTER_ID> --backup <BACKUP_ID> --network <VPC_NETWORK> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The new cluster is created without an error.

19. `google_alloydb_cluster.x`: *Change.* Add a primary instance: a restored cluster has none.

    ```sh
    gcloud alloydb instances create <ALLOYDB_INSTANCE_ID> --cluster <RESTORED_CLUSTER_ID> --instance-type PRIMARY --cpu-count <CPU_COUNT> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The instance is created without an error.

20. `google_alloydb_cluster.x`: *Read.* Check it is READY, note the address and check the data.

    ```sh
    gcloud alloydb instances describe <ALLOYDB_INSTANCE_ID> --cluster <RESTORED_CLUSTER_ID> --region europe-west2 --project acme-prod-1234 --format="value(state,ipAddress)"
    ```

    Expected: READY and an IP address.

21. `google_alloydb_cluster.x`: Cut over: point the application at the restored copy, then watch error rates.

22. `google_alloydb_cluster.x`: *Change.* Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm google_alloydb_cluster.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

23. `google_alloydb_cluster.x`: *Change.* Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_alloydb_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

24. `google_alloydb_cluster.x`: Change the name in the code to the restored one, and any setting the restore changed.

25. `google_alloydb_cluster.x`: *Read.* Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=google_alloydb_cluster.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

26. `google_alloydb_cluster.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

27. `google_bigquery_dataset.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_bigquery_dataset.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

28. `google_bigquery_dataset.x`: *Read.* List the tables of the dataset.

    ```sh
    bq --project_id=acme-prod-1234 ls <DATASET_ID>
    ```

    Expected: The tables of the dataset.

29. `google_bigquery_dataset.x`: *Change.* Back up the damaged table with a table snapshot.

    ```sh
    bq --project_id=acme-prod-1234 cp --snapshot --no_clobber <DATASET_ID>.<TABLE_ID> <DATASET_ID>.<SNAPSHOT_TABLE_ID>
    ```

    Expected: The copy job reports success.

30. `google_bigquery_dataset.x`: *Change.* Copy the table as it was before the damage into a new table. Time travel reaches back seven days at most.

    ```sh
    bq --project_id=acme-prod-1234 cp --no_clobber <DATASET_ID>.<TABLE_ID>@<RESTORE_TIME_MS> <DATASET_ID>.<RESTORED_TABLE_ID>
    ```

    Expected: The copy job reports success.

31. `google_bigquery_dataset.x`: *Read.* Check the schema and row count of the restored table.

    ```sh
    bq --project_id=acme-prod-1234 show <DATASET_ID>.<RESTORED_TABLE_ID>
    ```

    Expected: The schema and the number of rows.

32. `google_bigquery_dataset.x`: A deleted dataset comes back with the SQL statement `UNDROP SCHEMA`, inside the time travel window.

33. `google_bigquery_dataset.x`: Cut over: point the application at the restored copy, then watch error rates.

34. `google_bigquery_dataset.x`: *Read.* Terraform: expect no changes. A diff means the restore touched something the code manages.

    ```sh
    terraform -chdir=envs/prod plan -target=google_bigquery_dataset.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

35. `google_bigtable_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_bigtable_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

36. `google_bigtable_instance.x`: *Read.* List the backups.

    ```sh
    gcloud bigtable backups list --instance <BIGTABLE_INSTANCE_ID> --cluster <BIGTABLE_CLUSTER_ID> --project acme-prod-1234
    ```

    Expected: The backups with their state and expiry.

37. `google_bigtable_instance.x`: *Change.* Back up the live table now.

    ```sh
    gcloud bigtable backups create <SAFETY_SNAPSHOT_ID> --instance <BIGTABLE_INSTANCE_ID> --cluster <BIGTABLE_CLUSTER_ID> --table <TABLE_ID> --retention-period <RETENTION> --project acme-prod-1234
    ```

    Expected: The backup is created without an error.

38. `google_bigtable_instance.x`: *Change.* Restore the chosen backup into a new table.

    ```sh
    gcloud bigtable instances tables restore --source <BACKUP_ID> --source-instance <BIGTABLE_INSTANCE_ID> --source-cluster <BIGTABLE_CLUSTER_ID> --destination <RESTORED_TABLE_ID> --destination-instance <BIGTABLE_INSTANCE_ID> --project acme-prod-1234
    ```

    Expected: The table is restored without an error.

39. `google_bigtable_instance.x`: *Read.* Check the table and its column families, then read sample rows.

    ```sh
    gcloud bigtable instances tables describe <RESTORED_TABLE_ID> --instance <BIGTABLE_INSTANCE_ID> --project acme-prod-1234
    ```

    Expected: The table and its column families.

40. `google_bigtable_instance.x`: Cut over: point the application at the restored copy, then watch error rates.

41. `google_bigtable_instance.x`: *Read.* Terraform: expect no changes. A diff means the restore touched something the code manages.

    ```sh
    terraform -chdir=envs/prod plan -target=google_bigtable_instance.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

42. `google_compute_disk.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_compute_disk.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

43. `google_compute_disk.x`: *Read.* Note the type, size and the instances that use the disk.

    ```sh
    gcloud compute disks describe <DISK_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The type, size and the instances that use the disk.

44. `google_compute_disk.x`: *Change.* Back up the live disk with a snapshot.

    ```sh
    gcloud compute disks snapshot <DISK_NAME> --snapshot-names <SAFETY_SNAPSHOT_ID> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The snapshot is created without an error.

45. `google_compute_disk.x`: *Read.* List the snapshots and pick the last good one.

    ```sh
    gcloud compute snapshots list --filter "sourceDisk~<DISK_NAME>" --project acme-prod-1234
    ```

    Expected: The snapshots of the disk; choose one marked READY.

46. `google_compute_disk.x`: *Change.* Create a new disk from it of the same type and in the same zone; without --type it gets a standard disk. Here `<SNAPSHOT_ID>` is the snapshot's name.

    ```sh
    gcloud compute disks create <NEW_DISK_NAME> --source-snapshot <SNAPSHOT_ID> --type <DISK_TYPE> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The new disk is listed as READY.

47. `google_compute_disk.x`: *Destroy.* Stop writes to the old disk first, then detach it. A boot disk needs the instance stopped. The disk itself stays.

    ```sh
    gcloud compute instances detach-disk <VM_NAME> --disk <DISK_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The instance is updated without an error.

48. `google_compute_disk.x`: *Change.* Attach the new disk, mount it and check the files.

    ```sh
    gcloud compute instances attach-disk <VM_NAME> --disk <NEW_DISK_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The instance is updated without an error.

49. `google_compute_disk.x`: Cut over: point the application at the restored copy, then watch error rates.

50. `google_compute_disk.x`: *Change.* Terraform: release the address from the old disk. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm google_compute_disk.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

51. `google_compute_disk.x`: *Change.* Import the restored disk under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_compute_disk.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

52. `google_compute_disk.x`: Change the name in the code to the restored one, and any setting the restore changed.

53. `google_compute_disk.x`: *Read.* Plan: expect no changes. A diff means the code and the restored disk disagree: fix the code, not the disk.

    ```sh
    terraform -chdir=envs/prod plan -target=google_compute_disk.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

54. `google_compute_disk.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the disk, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

55. `google_filestore_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_filestore_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

56. `google_filestore_instance.x`: *Read.* List the backups.

    ```sh
    gcloud filestore backups list --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backups with their state and source.

57. `google_filestore_instance.x`: *Change.* Back up the live file share now.

    ```sh
    gcloud filestore backups create <SAFETY_SNAPSHOT_ID> --instance <FILESTORE_INSTANCE_ID> --instance-zone <ZONE> --file-share <SHARE_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backup is created without an error.

58. `google_filestore_instance.x`: *Change.* Create a new instance from the chosen backup. The live share is not overwritten.

    ```sh
    gcloud filestore instances create <RESTORED_FILESTORE_ID> --zone <ZONE> --tier <TIER> --network=name=<VPC_NETWORK> --file-share=name=<SHARE_NAME>,capacity=<CAPACITY>,source-backup=<BACKUP_ID>,source-backup-region=europe-west2 --project acme-prod-1234
    ```

    Expected: The new instance is created without an error.

59. `google_filestore_instance.x`: *Read.* Check it is READY, note its address, mount it and check the files.

    ```sh
    gcloud filestore instances describe <RESTORED_FILESTORE_ID> --zone <ZONE> --project acme-prod-1234 --format="yaml(state,networks)"
    ```

    Expected: READY and the network with its address.

60. `google_filestore_instance.x`: Cut over: point the application at the restored copy, then watch error rates.

61. `google_filestore_instance.x`: *Change.* Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm google_filestore_instance.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

62. `google_filestore_instance.x`: *Change.* Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_filestore_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

63. `google_filestore_instance.x`: Change the name in the code to the restored one, and any setting the restore changed.

64. `google_filestore_instance.x`: *Read.* Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=google_filestore_instance.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

65. `google_filestore_instance.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

66. `google_firestore_database.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_firestore_database.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

67. `google_firestore_database.x`: *Read.* Check point-in-time recovery and delete protection.

    ```sh
    gcloud firestore databases describe --database <DATABASE_ID> --project acme-prod-1234
    ```

    Expected: The database, with pointInTimeRecoveryEnablement and deleteProtectionState.

68. `google_firestore_database.x`: *Change.* Back up the live database with an export. It is billed as reads.

    ```sh
    gcloud firestore export gs://<BUCKET_NAME>/<EXPORT_PREFIX> --database <DATABASE_ID> --project acme-prod-1234
    ```

    Expected: The export operation is returned or finishes without an error.

69. `google_firestore_database.x`: *Change.* Point-in-time recovery on: clone the database as it was just before the damage into a new one. The time is a whole minute.

    ```sh
    gcloud firestore databases clone --source-database <DATABASE_RESOURCE_NAME> --snapshot-time <RESTORE_TIME_UTC> --destination-database <RESTORED_DATABASE_ID> --project acme-prod-1234
    ```

    Expected: A clone operation is started without an error.

70. `google_firestore_database.x`: *Read.* Otherwise list the scheduled backups.

    ```sh
    gcloud firestore backups list --location europe-west2 --project acme-prod-1234
    ```

    Expected: The backups with their names and snapshot times.

71. `google_firestore_database.x`: *Change.* Restore the chosen backup into a new database. `<BACKUP_ID>` is its full name from the list.

    ```sh
    gcloud firestore databases restore --source-backup <BACKUP_ID> --destination-database <RESTORED_DATABASE_ID> --project acme-prod-1234
    ```

    Expected: A restore operation is started without an error.

72. `google_firestore_database.x`: *Read.* Check the new database exists, then compare documents. Security rules and time-to-live policies do not come with it: set them again.

    ```sh
    gcloud firestore databases describe --database <RESTORED_DATABASE_ID> --project acme-prod-1234
    ```

    Expected: The new database is described.

73. `google_firestore_database.x`: Cut over: point the application at the restored copy, then watch error rates.

74. `google_firestore_database.x`: *Change.* Terraform: release the address from the old database. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm google_firestore_database.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

75. `google_firestore_database.x`: *Change.* Import the restored database under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_firestore_database.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

76. `google_firestore_database.x`: Change the name in the code to the restored one, and any setting the restore changed.

77. `google_firestore_database.x`: *Read.* Plan: expect no changes. A diff means the code and the restored database disagree: fix the code, not the database.

    ```sh
    terraform -chdir=envs/prod plan -target=google_firestore_database.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

78. `google_firestore_database.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the database, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

79. `google_redis_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_redis_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

80. `google_redis_instance.x`: *Read.* Note the tier, size, version, network, AUTH and in-transit encryption.

    ```sh
    gcloud redis instances describe <REDIS_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The tier, memory size and version.

81. `google_redis_instance.x`: *Change.* Back up: export the live data to a bucket, under a new file name.

    ```sh
    gcloud redis instances export gs://<BUCKET_NAME>/<DUMP_FILE> <REDIS_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The export finishes without an error.

82. `google_redis_instance.x`: *Change.* Create a new instance for the restored data, on the same network. Turn AUTH and in-transit encryption on if the old one has them: they are off unless asked for.

    ```sh
    gcloud redis instances create <RESTORED_REDIS_NAME> --size <SIZE_GB> --tier <TIER> --region europe-west2 --network <VPC_NETWORK> --project acme-prod-1234
    ```

    Expected: The new instance is created without an error.

83. `google_redis_instance.x`: *Destroy.* Import the last good export into it. Here `<DUMP_FILE>` is that older export. An import overwrites its target: never name the live instance.

    ```sh
    gcloud redis instances import gs://<BUCKET_NAME>/<DUMP_FILE> <RESTORED_REDIS_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The import finishes without an error.

84. `google_redis_instance.x`: *Read.* Check it is READY, note the host and check the keys you expect.

    ```sh
    gcloud redis instances describe <RESTORED_REDIS_NAME> --region europe-west2 --project acme-prod-1234 --format="value(state,host,port)"
    ```

    Expected: READY, the host and the port.

85. `google_redis_instance.x`: Cut over: point the application at the restored copy, then watch error rates.

86. `google_redis_instance.x`: *Change.* Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm google_redis_instance.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

87. `google_redis_instance.x`: *Change.* Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_redis_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

88. `google_redis_instance.x`: Change the name in the code to the restored one, and any setting the restore changed.

89. `google_redis_instance.x`: *Read.* Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=google_redis_instance.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

90. `google_redis_instance.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

91. `google_spanner_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show google_spanner_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

92. `google_spanner_instance.x`: *Read.* List the backups of the instance's databases.

    ```sh
    gcloud spanner backups list --instance <SPANNER_INSTANCE_ID> --project acme-prod-1234
    ```

    Expected: The backups with their database, state and expiry.

93. `google_spanner_instance.x`: *Change.* Back up the damaged database now.

    ```sh
    gcloud spanner backups create <SAFETY_SNAPSHOT_ID> --instance <SPANNER_INSTANCE_ID> --database <DATABASE_ID> --retention-period <RETENTION> --project acme-prod-1234
    ```

    Expected: The backup is created without an error.

94. `google_spanner_instance.x`: *Change.* Restore the chosen backup into a new database on the same instance.

    ```sh
    gcloud spanner databases restore --source-backup <BACKUP_ID> --source-instance <SPANNER_INSTANCE_ID> --destination-database <RESTORED_DATABASE_ID> --destination-instance <SPANNER_INSTANCE_ID> --project acme-prod-1234
    ```

    Expected: The database is restored without an error.

95. `google_spanner_instance.x`: *Read.* Check it is READY, then compare row counts.

    ```sh
    gcloud spanner databases describe <RESTORED_DATABASE_ID> --instance <SPANNER_INSTANCE_ID> --project acme-prod-1234
    ```

    Expected: The state is READY.

96. `google_spanner_instance.x`: Cut over: point the application at the restored copy, then watch error rates.

97. `google_spanner_instance.x`: *Read.* Terraform: expect no changes. A diff means the restore touched something the code manages.

    ```sh
    terraform -chdir=envs/prod plan -target=google_spanner_instance.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_alloydb_cluster.dr`: Point the application back at the old cluster. Do this first; it is the only step that restores service. What was written to the restored cluster since the cut-over is not in the old one: copy across what matters.

2. `google_alloydb_cluster.dr`: *Change.* Release the address from the restored cluster.

   ```sh
   terraform -chdir=envs/prod state rm google_alloydb_cluster.dr
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

3. `google_alloydb_cluster.dr`: *Change.* Import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import google_alloydb_cluster.dr <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `google_alloydb_cluster.x`: Point the application back at the old cluster. Do this first; it is the only step that restores service. What was written to the restored cluster since the cut-over is not in the old one: copy across what matters.

5. `google_alloydb_cluster.x`: *Change.* Release the address from the restored cluster.

   ```sh
   terraform -chdir=envs/prod state rm google_alloydb_cluster.x
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

6. `google_alloydb_cluster.x`: *Change.* Import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import google_alloydb_cluster.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

7. `google_bigquery_dataset.x`: Delete the restored tables. The live tables were not changed.

8. `google_bigtable_instance.x`: Delete the restored table. The live table was not changed.

9. `google_compute_disk.x`: *Destroy.* Stop writes to the new disk first, then detach it. It stays, with whatever was written to it.

   ```sh
   gcloud compute instances detach-disk <VM_NAME> --disk <NEW_DISK_NAME> --zone <ZONE> --project acme-prod-1234
   ```

   Expected: The instance is updated without an error.

10. `google_compute_disk.x`: *Change.* Attach the old disk again.

    ```sh
    gcloud compute instances attach-disk <VM_NAME> --disk <DISK_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The instance is updated without an error.

11. `google_compute_disk.x`: *Change.* Release the address from the restored disk.

    ```sh
    terraform -chdir=envs/prod state rm google_compute_disk.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

12. `google_compute_disk.x`: *Change.* Import the old disk back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_compute_disk.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

13. `google_filestore_instance.x`: Point the application back at the old instance. Do this first; it is the only step that restores service. What was written to the restored instance since the cut-over is not in the old one: copy across what matters.

14. `google_filestore_instance.x`: *Change.* Release the address from the restored instance.

    ```sh
    terraform -chdir=envs/prod state rm google_filestore_instance.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

15. `google_filestore_instance.x`: *Change.* Import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_filestore_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

16. `google_firestore_database.x`: Point the application back at the old database. Do this first; it is the only step that restores service. What was written to the restored database since the cut-over is not in the old one: copy across what matters.

17. `google_firestore_database.x`: *Change.* Release the address from the restored database.

    ```sh
    terraform -chdir=envs/prod state rm google_firestore_database.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

18. `google_firestore_database.x`: *Change.* Import the old database back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_firestore_database.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

19. `google_redis_instance.x`: Point the application back at the old instance. Do this first; it is the only step that restores service. What was written to the restored instance since the cut-over is not in the old one: copy across what matters.

20. `google_redis_instance.x`: *Change.* Release the address from the restored instance.

    ```sh
    terraform -chdir=envs/prod state rm google_redis_instance.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

21. `google_redis_instance.x`: *Change.* Import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_redis_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

22. `google_spanner_instance.x`: Point the application back at the old database. It was not changed.
