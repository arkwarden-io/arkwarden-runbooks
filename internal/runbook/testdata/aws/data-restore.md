# Restore a data store

Restore into a new copy from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live data is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_docdb_cluster.x`
- `aws_dynamodb_table.x`
- `aws_ebs_volume.x`
- `aws_efs_file_system.x`
- `aws_elasticache_cluster.x`
- `aws_elasticache_replication_group.x`
- `aws_neptune_cluster.x`
- `aws_opensearch_domain.x`
- `aws_redshift_cluster.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: The live data store keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy. Swapping a disk or volume needs writes to it stopped.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read and write the state; read the root module's resources through its providers
- AWS: `backup:DescribeBackupJob`, `backup:DescribeRestoreJob`, `backup:GetRecoveryPointRestoreMetadata`, `backup:ListRecoveryPointsByResource`, `backup:StartBackupJob`, `backup:StartRestoreJob`, `dynamodb:BatchWriteItem`, `dynamodb:CreateBackup`, `dynamodb:DeleteItem`, `dynamodb:DescribeContinuousBackups`, `dynamodb:DescribeTable`, `dynamodb:GetItem`, `dynamodb:ListBackups`, `dynamodb:PutItem`, `dynamodb:Query`, `dynamodb:RestoreTableFromBackup`, `dynamodb:RestoreTableToPointInTime`, `dynamodb:Scan`, `dynamodb:UpdateItem`, `ec2:AttachVolume`, `ec2:CreateSnapshot`, `ec2:CreateVolume`, `ec2:DescribeSnapshots`, `ec2:DescribeVolumes`, `ec2:DetachVolume`, `elasticache:CreateCacheCluster`, `elasticache:CreateReplicationGroup`, `elasticache:CreateSnapshot`, `elasticache:DescribeCacheClusters`, `elasticache:DescribeReplicationGroups`, `elasticache:DescribeSnapshots`, `es:DescribeDomain`, `iam:PassRole` (on the backup role), `rds:AddTagsToResource`, `rds:CreateDBClusterSnapshot`, `rds:CreateDBInstance`, `rds:DescribeDBClusterSnapshots`, `rds:DescribeDBClusters`, `rds:DescribeDBInstances`, `rds:ModifyDBCluster`, `rds:RestoreDBClusterFromSnapshot`, `rds:RestoreDBClusterToPointInTime`, `redshift:CreateClusterSnapshot`, `redshift:DescribeClusterSnapshots`, `redshift:DescribeClusters`, `redshift:RestoreFromClusterSnapshot`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AVAILABILITY_ZONE>` | Availability zone for the new volume, the same as the instance that will use it. |
| `<BACKUP_ARN>` | ARN of the backup, from the backup list. |
| `<BACKUP_JOB_ID>` | Job ID that start-backup-job returned. |
| `<BACKUP_NAME>` | Name for the backup. |
| `<BACKUP_ROLE_ARN>` | ARN of the IAM role AWS Backup uses. |
| `<BACKUP_VAULT_NAME>` | Name of the backup vault. |
| `<CACHE_CLUSTER_ID>` | ID of the live cache cluster. |
| `<CACHE_PARAMETER_GROUP>` | Parameter group of the live cache. A restore that names none can get the default one. |
| `<CACHE_SUBNET_GROUP>` | Cache subnet group of the live cache. |
| `<CLUSTER_PARAMETER_GROUP>` | Parameter group of the live data warehouse cluster. |
| `<CLUSTER_SUBNET_GROUP>` | Subnet group of the live data warehouse cluster. |
| `<DB_CLUSTER_ID>` | Identifier of the database cluster. |
| `<DB_CLUSTER_PARAMETER_GROUP>` | DB cluster parameter group of the live cluster. A restore otherwise uses the default group. |
| `<DB_INSTANCE_CLASS>` | Instance class for the restored cluster's writer, the same as the live one. |
| `<DB_SUBNET_GROUP>` | DB subnet group of the live database. A restore otherwise uses the default group. |
| `<DESCRIPTION>` | A short description, in quotes. |
| `<DEVICE_NAME>` | Device name the volume had, such as /dev/sdf. |
| `<DOMAIN_NAME>` | Name of the search domain. |
| `<ENGINE>` | Engine of the live cluster, such as aurora-postgresql, redis or valkey. |
| `<FILE_SYSTEM_ARN>` | ARN of the file system. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<INSTANCE_ID>` | ID of the virtual machine instance. |
| `<NEW_VOLUME_ID>` | ID of the volume that create-volume returned. |
| `<RECOVERY_POINT_ARN>` | ARN of the recovery point to restore, from the list. |
| `<REDSHIFT_CLUSTER_ID>` | Identifier of the live data warehouse cluster. |
| `<REPLICATION_GROUP_ID>` | ID of the live replication group. |
| `<RESTORED_CACHE_CLUSTER_ID>` | ID for the restored cache cluster. It must not exist yet. |
| `<RESTORED_DB_CLUSTER_ID>` | Name for the restored cluster. It must not exist yet. |
| `<RESTORED_DB_INSTANCE_ID>` | Name for the restored instance. It must not exist yet. |
| `<RESTORED_REDSHIFT_CLUSTER_ID>` | Identifier for the restored cluster. It must not exist yet. |
| `<RESTORED_REPLICATION_GROUP_ID>` | ID for the restored replication group. It must not exist yet. |
| `<RESTORED_TABLE_NAME>` | Name for the restored table. It must not exist yet. |
| `<RESTORE_JOB_ID>` | Job ID that start-restore-job returned. |
| `<RESTORE_METADATA_FILE>` | JSON file with the restore metadata, edited from the recovery point's own. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SAFETY_SNAPSHOT_ID>` | Name for the backup you take before changing anything. It must not exist yet. |
| `<SECURITY_GROUP_IDS>` | VPC security group IDs of the live database. A restore otherwise uses the default group. |
| `<SNAPSHOT_ID>` | Snapshot to restore from, taken from the snapshot list. |
| `<TABLE_NAME>` | Name of the live table. |
| `<VOLUME_ID>` | ID of the live volume. |
| `<VOLUME_TYPE>` | Type of the live volume, such as gp3. |

## Steps

1. `aws_docdb_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show aws_docdb_cluster.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `aws_docdb_cluster.x`: *Read.* Check the DocumentDB cluster's backups and note the latest restorable time, the subnet group and the parameter group.

   ```sh
   aws docdb describe-db-clusters --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime,DBSubnetGroup,DBClusterParameterGroup]"
   ```

   Expected: available, the retention in days, the latest restorable time, the subnet group and the parameter group.

3. `aws_docdb_cluster.x`: *Change.* Back up the live cluster with a snapshot, so nothing is lost if the restore goes wrong.

   ```sh
   aws docdb create-db-cluster-snapshot --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <SAFETY_SNAPSHOT_ID>
   ```

   Expected: The cluster snapshot is returned with the status creating.

4. `aws_docdb_cluster.x`: *Change.* Restore to a new cluster at a time just before the damage.

   ```sh
   aws docdb restore-db-cluster-to-point-in-time --region eu-west-1 --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS>
   ```

   Expected: The new cluster is returned with the status creating.

5. `aws_docdb_cluster.x`: *Read.* To restore a snapshot instead, list them.

   ```sh
   aws docdb describe-db-cluster-snapshots --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID>
   ```

   Expected: The cluster snapshots with their times and status.

6. `aws_docdb_cluster.x`: *Change.* Restore the chosen snapshot to a new cluster.

   ```sh
   aws docdb restore-db-cluster-from-snapshot --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine docdb --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
   ```

   Expected: The new cluster is returned.

7. `aws_docdb_cluster.x`: *Read.* Wait for the new cluster: repeat until it reads available. An instance cannot be added before.

   ```sh
   aws docdb describe-db-clusters --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].[Status,Endpoint]"
   ```

   Expected: available and the new endpoint.

8. `aws_docdb_cluster.x`: *Change.* After a restore to a point in time, set the parameter group: that restore gives the new cluster the default one.

   ```sh
   aws docdb modify-db-cluster --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP> --apply-immediately
   ```

   Expected: The cluster is returned with the parameter group.

9. `aws_docdb_cluster.x`: *Change.* Add an instance: a restored cluster has none.

   ```sh
   aws docdb create-db-instance --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine docdb
   ```

   Expected: The instance is returned with the status creating.

10. `aws_docdb_cluster.x`: *Read.* Wait until the instance is available.

    ```sh
    aws docdb wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

    Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

11. `aws_docdb_cluster.x`: *Read.* Get the endpoint, then check the data.

    ```sh
    aws docdb describe-db-clusters --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].[Status,Endpoint]"
    ```

    Expected: available and the new endpoint.

12. `aws_docdb_cluster.x`: Cut over: point the application at the restored copy, then watch error rates.

13. `aws_docdb_cluster.x`: *Change.* Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_docdb_cluster.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

14. `aws_docdb_cluster.x`: *Change.* Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_docdb_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

15. `aws_docdb_cluster.x`: Change the name in the code to the restored one, and any setting the restore changed.

16. `aws_docdb_cluster.x`: *Read.* Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_docdb_cluster.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

17. `aws_docdb_cluster.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

18. `aws_dynamodb_table.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_dynamodb_table.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

19. `aws_dynamodb_table.x`: *Read.* Check point-in-time recovery and note the earliest and latest restorable times.

    ```sh
    aws dynamodb describe-continuous-backups --region eu-west-1 --table-name <TABLE_NAME>
    ```

    Expected: PointInTimeRecoveryStatus, with the earliest and latest restorable times when it is ENABLED.

20. `aws_dynamodb_table.x`: *Change.* Back up the live table as it is now, so nothing is lost if the restore goes wrong.

    ```sh
    aws dynamodb create-backup --region eu-west-1 --table-name <TABLE_NAME> --backup-name <BACKUP_NAME>
    ```

    Expected: The backup's ARN is returned, with the status CREATING or AVAILABLE.

21. `aws_dynamodb_table.x`: *Change.* Point-in-time recovery on: restore to a new table at a time just before the damage.

    ```sh
    aws dynamodb restore-table-to-point-in-time --region eu-west-1 --source-table-name <TABLE_NAME> --target-table-name <RESTORED_TABLE_NAME> --restore-date-time <RESTORE_TIME_UTC>
    ```

    Expected: The new table is returned with the status CREATING.

22. `aws_dynamodb_table.x`: *Read.* Without it, list the backups.

    ```sh
    aws dynamodb list-backups --region eu-west-1 --table-name <TABLE_NAME>
    ```

    Expected: The backups with their ARNs, times and status.

23. `aws_dynamodb_table.x`: *Change.* Restore the chosen backup to a new table.

    ```sh
    aws dynamodb restore-table-from-backup --region eu-west-1 --target-table-name <RESTORED_TABLE_NAME> --backup-arn <BACKUP_ARN>
    ```

    Expected: The new table is returned with the status CREATING.

24. `aws_dynamodb_table.x`: *Read.* Wait until the new table exists.

    ```sh
    aws dynamodb wait table-exists --region eu-west-1 --table-name <RESTORED_TABLE_NAME>
    ```

    Expected: The command returns with no output once the table exists. If it gives up first (exit code 255), run it again.

25. `aws_dynamodb_table.x`: *Read.* Check it is ACTIVE and compare items. A restore does not copy auto scaling, alarms, tags, streams, time to live, point-in-time recovery or policies: set them again, in the code where the code has them.

    ```sh
    aws dynamodb describe-table --region eu-west-1 --table-name <RESTORED_TABLE_NAME> --query "Table.[TableStatus,ItemCount,TableArn]"
    ```

    Expected: ACTIVE, the item count and the new table's ARN. The count is updated only every few hours.

26. `aws_dynamodb_table.x`: Cut over: point the application at the restored copy, then watch error rates.

27. `aws_dynamodb_table.x`: *Change.* Terraform: release the address from the old table. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_dynamodb_table.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

28. `aws_dynamodb_table.x`: *Change.* Import the restored table under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_dynamodb_table.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

29. `aws_dynamodb_table.x`: Change the name in the code to the restored one, and any setting the restore changed.

30. `aws_dynamodb_table.x`: *Read.* Plan: expect no changes. A diff means the code and the restored table disagree: fix the code, not the table.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_dynamodb_table.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

31. `aws_dynamodb_table.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the table, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

32. `aws_ebs_volume.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_ebs_volume.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

33. `aws_ebs_volume.x`: *Read.* Note the zone, type, size, IOPS, throughput and which instance and device the volume is attached to.

    ```sh
    aws ec2 describe-volumes --region eu-west-1 --volume-ids <VOLUME_ID> --query "Volumes[0].[AvailabilityZone,VolumeType,Size,Iops,Throughput,Attachments]"
    ```

    Expected: The zone, type, size, IOPS, throughput and attachment of the volume.

34. `aws_ebs_volume.x`: *Change.* Back up the live volume with a snapshot.

    ```sh
    aws ec2 create-snapshot --region eu-west-1 --volume-id <VOLUME_ID> --description <DESCRIPTION>
    ```

    Expected: A SnapshotId is returned with the state pending. Note it.

35. `aws_ebs_volume.x`: *Read.* Wait until the snapshot is complete. `<SAFETY_SNAPSHOT_ID>` here is the ID the last command returned.

    ```sh
    aws ec2 wait snapshot-completed --region eu-west-1 --snapshot-ids <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The command returns with no output once the snapshot is complete. If it gives up first (exit code 255), run it again.

36. `aws_ebs_volume.x`: *Read.* List the snapshots and pick the last good one.

    ```sh
    aws ec2 describe-snapshots --region eu-west-1 --filters Name=volume-id,Values=<VOLUME_ID> --query "Snapshots[].[SnapshotId,StartTime,State]" --output table
    ```

    Expected: A table of the volume's snapshots with their times.

37. `aws_ebs_volume.x`: *Change.* Create a new volume from it in the same zone. io1 and io2 need --iops. gp3 gets the default IOPS and throughput unless you give --iops and --throughput.

    ```sh
    aws ec2 create-volume --region eu-west-1 --snapshot-id <SNAPSHOT_ID> --availability-zone <AVAILABILITY_ZONE> --volume-type <VOLUME_TYPE>
    ```

    Expected: A new VolumeId is returned. Note it.

38. `aws_ebs_volume.x`: *Read.* Wait until it is available.

    ```sh
    aws ec2 wait volume-available --region eu-west-1 --volume-ids <NEW_VOLUME_ID>
    ```

    Expected: The command returns with no output once the volume is available. If it gives up first (exit code 255), run it again.

39. `aws_ebs_volume.x`: *Destroy.* Stop writes to the old volume first (unmount it or stop the instance), then detach it. The volume itself stays.

    ```sh
    aws ec2 detach-volume --region eu-west-1 --volume-id <VOLUME_ID>
    ```

    Expected: The state is detaching.

40. `aws_ebs_volume.x`: *Read.* Wait until the old volume is detached. Detaching takes a moment, and the device is in use until then.

    ```sh
    aws ec2 wait volume-available --region eu-west-1 --volume-ids <VOLUME_ID>
    ```

    Expected: The command returns with no output once the volume is available. If it gives up first (exit code 255), run it again.

41. `aws_ebs_volume.x`: *Change.* Attach the new volume on the same device, mount it and check the files.

    ```sh
    aws ec2 attach-volume --region eu-west-1 --volume-id <NEW_VOLUME_ID> --instance-id <INSTANCE_ID> --device <DEVICE_NAME>
    ```

    Expected: The state is attaching.

42. `aws_ebs_volume.x`: Cut over: point the application at the restored copy, then watch error rates.

43. `aws_ebs_volume.x`: *Change.* Terraform: release the address from the old volume. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_ebs_volume.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

44. `aws_ebs_volume.x`: *Change.* Import the restored volume under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_ebs_volume.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

45. `aws_ebs_volume.x`: Change the name in the code to the restored one, and any setting the restore changed.

46. `aws_ebs_volume.x`: *Read.* Plan: expect no changes. A diff means the code and the restored volume disagree: fix the code, not the volume.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_ebs_volume.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

47. `aws_ebs_volume.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the volume, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

48. `aws_efs_file_system.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_efs_file_system.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

49. `aws_efs_file_system.x`: *Read.* List the recovery points AWS Backup holds. None means there is no backup to restore from.

    ```sh
    aws backup list-recovery-points-by-resource --region eu-west-1 --resource-arn <FILE_SYSTEM_ARN>
    ```

    Expected: The recovery points with their ARNs, times and vault.

50. `aws_efs_file_system.x`: *Change.* Back up the file system as it is now.

    ```sh
    aws backup start-backup-job --region eu-west-1 --backup-vault-name <BACKUP_VAULT_NAME> --resource-arn <FILE_SYSTEM_ARN> --iam-role-arn <BACKUP_ROLE_ARN>
    ```

    Expected: A BackupJobId is returned.

51. `aws_efs_file_system.x`: *Read.* Check that job completes.

    ```sh
    aws backup describe-backup-job --region eu-west-1 --backup-job-id <BACKUP_JOB_ID>
    ```

    Expected: COMPLETED is shown. If it still says RUNNING, run it again before going on.

52. `aws_efs_file_system.x`: *Read.* Read the restore metadata of the chosen recovery point. Save it to a file and set it to restore to a new file system.

    ```sh
    aws backup get-recovery-point-restore-metadata --region eu-west-1 --backup-vault-name <BACKUP_VAULT_NAME> --recovery-point-arn <RECOVERY_POINT_ARN>
    ```

    Expected: The restore metadata of the recovery point.

53. `aws_efs_file_system.x`: *Change.* Start the restore.

    ```sh
    aws backup start-restore-job --region eu-west-1 --recovery-point-arn <RECOVERY_POINT_ARN> --iam-role-arn <BACKUP_ROLE_ARN> --metadata file://<RESTORE_METADATA_FILE>
    ```

    Expected: A RestoreJobId is returned.

54. `aws_efs_file_system.x`: *Read.* Check it completes and note the new file system ID.

    ```sh
    aws backup describe-restore-job --region eu-west-1 --restore-job-id <RESTORE_JOB_ID>
    ```

    Expected: COMPLETED and the ARN of the new file system. If it still says RUNNING, run it again.

55. `aws_efs_file_system.x`: Create mount targets for the new file system as the code does for the old one, mount it and check the files.

56. `aws_efs_file_system.x`: Cut over: point the application at the restored copy, then watch error rates.

57. `aws_efs_file_system.x`: *Change.* Terraform: release the address from the old file system. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_efs_file_system.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

58. `aws_efs_file_system.x`: *Change.* Import the restored file system under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_efs_file_system.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

59. `aws_efs_file_system.x`: Change the name in the code to the restored one, and any setting the restore changed.

60. `aws_efs_file_system.x`: *Read.* Plan: expect no changes. A diff means the code and the restored file system disagree: fix the code, not the file system.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_efs_file_system.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

61. `aws_efs_file_system.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the file system, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

62. `aws_elasticache_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_elasticache_cluster.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

63. `aws_elasticache_cluster.x`: *Read.* List the snapshots. Only Redis and Valkey have them: a Memcached cluster cannot be restored, only rebuilt and refilled.

    ```sh
    aws elasticache describe-snapshots --region eu-west-1 --cache-cluster-id <CACHE_CLUSTER_ID>
    ```

    Expected: The snapshots with their names, times and status.

64. `aws_elasticache_cluster.x`: *Change.* Back up the live cluster with a snapshot.

    ```sh
    aws elasticache create-snapshot --region eu-west-1 --cache-cluster-id <CACHE_CLUSTER_ID> --snapshot-name <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The snapshot is returned with the status creating.

65. `aws_elasticache_cluster.x`: *Change.* Create a new cluster from the chosen snapshot, in the same subnet group, security groups and parameter group. Before you run it, add an option for each other setting the code gives the live one: a restore may not carry it over. Look for in-transit encryption, the AUTH token, automatic backups, log delivery and tags.

    ```sh
    aws elasticache create-cache-cluster --region eu-west-1 --cache-cluster-id <RESTORED_CACHE_CLUSTER_ID> --snapshot-name <SNAPSHOT_ID> --engine <ENGINE> --cache-subnet-group-name <CACHE_SUBNET_GROUP> --security-group-ids <SECURITY_GROUP_IDS> --cache-parameter-group-name <CACHE_PARAMETER_GROUP>
    ```

    Expected: The new cache cluster is returned with the status creating.

66. `aws_elasticache_cluster.x`: *Read.* Wait until it is available.

    ```sh
    aws elasticache wait cache-cluster-available --region eu-west-1 --cache-cluster-id <RESTORED_CACHE_CLUSTER_ID>
    ```

    Expected: The command returns with no output once the cluster is available. If it gives up first (exit code 255), run it again.

67. `aws_elasticache_cluster.x`: *Read.* Note its endpoint and check the keys you expect are there.

    ```sh
    aws elasticache describe-cache-clusters --region eu-west-1 --cache-cluster-id <RESTORED_CACHE_CLUSTER_ID> --show-cache-node-info
    ```

    Expected: The status is available and each node has an endpoint.

68. `aws_elasticache_cluster.x`: Cut over: point the application at the restored copy, then watch error rates.

69. `aws_elasticache_cluster.x`: *Change.* Terraform: release the address from the old cache cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_elasticache_cluster.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

70. `aws_elasticache_cluster.x`: *Change.* Import the restored cache cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_elasticache_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

71. `aws_elasticache_cluster.x`: Change the name in the code to the restored one, and any setting the restore changed.

72. `aws_elasticache_cluster.x`: *Read.* Plan: expect no changes. A diff means the code and the restored cache cluster disagree: fix the code, not the cache cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_elasticache_cluster.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

73. `aws_elasticache_cluster.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cache cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

74. `aws_elasticache_replication_group.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_elasticache_replication_group.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

75. `aws_elasticache_replication_group.x`: *Read.* List the snapshots. Memcached has none, so there is nothing to restore there.

    ```sh
    aws elasticache describe-snapshots --region eu-west-1 --replication-group-id <REPLICATION_GROUP_ID>
    ```

    Expected: The snapshots with their names, times and status.

76. `aws_elasticache_replication_group.x`: *Change.* Back up the live replication group with a snapshot.

    ```sh
    aws elasticache create-snapshot --region eu-west-1 --replication-group-id <REPLICATION_GROUP_ID> --snapshot-name <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The snapshot is returned with the status creating.

77. `aws_elasticache_replication_group.x`: *Change.* Create a new replication group from the chosen snapshot, in the same subnet group, security groups and parameter group. Before you run it, add an option for each other setting the code gives the live one: a restore may not carry it over, and encryption at rest cannot be changed afterwards. Look for in-transit and at-rest encryption and their KMS key, the AUTH token or user groups, replicas, automatic failover (cluster mode needs it), Multi-AZ, automatic backups, log delivery and tags.

    ```sh
    aws elasticache create-replication-group --region eu-west-1 --replication-group-id <RESTORED_REPLICATION_GROUP_ID> --replication-group-description <DESCRIPTION> --snapshot-name <SNAPSHOT_ID> --cache-subnet-group-name <CACHE_SUBNET_GROUP> --security-group-ids <SECURITY_GROUP_IDS> --cache-parameter-group-name <CACHE_PARAMETER_GROUP>
    ```

    Expected: The new replication group is returned with the status creating.

78. `aws_elasticache_replication_group.x`: *Read.* Wait until it is available.

    ```sh
    aws elasticache wait replication-group-available --region eu-west-1 --replication-group-id <RESTORED_REPLICATION_GROUP_ID>
    ```

    Expected: The command returns with no output once the group is available. If it gives up first (exit code 255), run it again.

79. `aws_elasticache_replication_group.x`: *Read.* Note its endpoint and check the keys you expect are there.

    ```sh
    aws elasticache describe-replication-groups --region eu-west-1 --replication-group-id <RESTORED_REPLICATION_GROUP_ID>
    ```

    Expected: The status is available and the endpoint is shown.

80. `aws_elasticache_replication_group.x`: Cut over: point the application at the restored copy, then watch error rates.

81. `aws_elasticache_replication_group.x`: *Change.* Terraform: release the address from the old replication group. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_elasticache_replication_group.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

82. `aws_elasticache_replication_group.x`: *Change.* Import the restored replication group under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_elasticache_replication_group.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

83. `aws_elasticache_replication_group.x`: Change the name in the code to the restored one, and any setting the restore changed.

84. `aws_elasticache_replication_group.x`: *Read.* Plan: expect no changes. A diff means the code and the restored replication group disagree: fix the code, not the replication group.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_elasticache_replication_group.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

85. `aws_elasticache_replication_group.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the replication group, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

86. `aws_neptune_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_neptune_cluster.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

87. `aws_neptune_cluster.x`: *Read.* Check the Neptune cluster's backups and note the latest restorable time, the subnet group and the parameter group.

    ```sh
    aws neptune describe-db-clusters --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime,DBSubnetGroup,DBClusterParameterGroup]"
    ```

    Expected: available, the retention in days, the latest restorable time, the subnet group and the parameter group.

88. `aws_neptune_cluster.x`: *Change.* Back up the live cluster with a snapshot, so nothing is lost if the restore goes wrong.

    ```sh
    aws neptune create-db-cluster-snapshot --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The cluster snapshot is returned with the status creating.

89. `aws_neptune_cluster.x`: *Change.* Restore to a new cluster at a time just before the damage.

    ```sh
    aws neptune restore-db-cluster-to-point-in-time --region eu-west-1 --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
    ```

    Expected: The new cluster is returned with the status creating.

90. `aws_neptune_cluster.x`: *Read.* To restore a snapshot instead, list them.

    ```sh
    aws neptune describe-db-cluster-snapshots --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID>
    ```

    Expected: The cluster snapshots with their times and status.

91. `aws_neptune_cluster.x`: *Change.* Restore the chosen snapshot to a new cluster.

    ```sh
    aws neptune restore-db-cluster-from-snapshot --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine neptune --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
    ```

    Expected: The new cluster is returned.

92. `aws_neptune_cluster.x`: *Read.* Wait for the new cluster: repeat until it reads available. An instance cannot be added before.

    ```sh
    aws neptune describe-db-clusters --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].[Status,Endpoint]"
    ```

    Expected: available and the new endpoint.

93. `aws_neptune_cluster.x`: *Change.* Add an instance: a restored cluster has none.

    ```sh
    aws neptune create-db-instance --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine neptune
    ```

    Expected: The instance is returned with the status creating.

94. `aws_neptune_cluster.x`: *Read.* Wait until the instance is available.

    ```sh
    aws neptune wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

    Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

95. `aws_neptune_cluster.x`: *Read.* Get the endpoint, then check the data.

    ```sh
    aws neptune describe-db-clusters --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].[Status,Endpoint]"
    ```

    Expected: available and the new endpoint.

96. `aws_neptune_cluster.x`: Cut over: point the application at the restored copy, then watch error rates.

97. `aws_neptune_cluster.x`: *Change.* Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_neptune_cluster.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

98. `aws_neptune_cluster.x`: *Change.* Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_neptune_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

99. `aws_neptune_cluster.x`: Change the name in the code to the restored one, and any setting the restore changed.

100. `aws_neptune_cluster.x`: *Read.* Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

     ```sh
     terraform -chdir=envs/prod plan -target=aws_neptune_cluster.x
     ```

     Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

101. `aws_neptune_cluster.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

102. `aws_opensearch_domain.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

     ```sh
     terraform -chdir=envs/prod state show aws_opensearch_domain.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

103. `aws_opensearch_domain.x`: *Read.* Note the domain's version and endpoint.

     ```sh
     aws opensearch describe-domain --region eu-west-1 --domain-name <DOMAIN_NAME> --query "DomainStatus.[Processing,EngineVersion,Endpoint,Endpoints]"
     ```

     Expected: Whether a change is in progress, the engine version and the endpoint.

104. `aws_opensearch_domain.x`: Back up first: take a manual snapshot into your own repository (`PUT _snapshot/<repository>/<name>`), sent as a signed request. If no repository is registered, register one before you need it.

105. `aws_opensearch_domain.x`: List the automated snapshots with `GET _snapshot/cs-automated/_all`. An encrypted domain uses `cs-automated-enc`. Send it from OpenSearch Dashboards or as a signed request.

106. `aws_opensearch_domain.x`: Restore only the damaged indices under new names: `POST _snapshot/cs-automated/<name>/_restore` with `indices`, `rename_pattern` and `rename_replacement`.

107. `aws_opensearch_domain.x`: Check document counts, then move the index alias to the restored index.

108. `aws_opensearch_domain.x`: Cut over: point the application at the restored copy, then watch error rates.

109. `aws_opensearch_domain.x`: *Read.* Terraform: expect no changes. A diff means the restore touched something the code manages.

     ```sh
     terraform -chdir=envs/prod plan -target=aws_opensearch_domain.x
     ```

     Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

110. `aws_redshift_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

     ```sh
     terraform -chdir=envs/prod state show aws_redshift_cluster.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

111. `aws_redshift_cluster.x`: *Read.* List the snapshots and pick the last one before the damage.

     ```sh
     aws redshift describe-cluster-snapshots --region eu-west-1 --cluster-identifier <REDSHIFT_CLUSTER_ID>
     ```

     Expected: The snapshots with their times and status.

112. `aws_redshift_cluster.x`: *Change.* Back up the live cluster with a manual snapshot.

     ```sh
     aws redshift create-cluster-snapshot --region eu-west-1 --cluster-identifier <REDSHIFT_CLUSTER_ID> --snapshot-identifier <SAFETY_SNAPSHOT_ID>
     ```

     Expected: The snapshot is returned with the status creating.

113. `aws_redshift_cluster.x`: *Read.* Wait until it is available.

     ```sh
     aws redshift wait snapshot-available --region eu-west-1 --snapshot-identifier <SAFETY_SNAPSHOT_ID>
     ```

     Expected: The command returns with no output once the snapshot is available. If it gives up first (exit code 255), run it again.

114. `aws_redshift_cluster.x`: *Change.* Restore the chosen snapshot to a new cluster, in the same network and with the same parameter group.

     ```sh
     aws redshift restore-from-cluster-snapshot --region eu-west-1 --cluster-identifier <RESTORED_REDSHIFT_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --cluster-subnet-group-name <CLUSTER_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --cluster-parameter-group-name <CLUSTER_PARAMETER_GROUP>
     ```

     Expected: The new cluster is returned with the status creating.

115. `aws_redshift_cluster.x`: *Read.* Wait until the restore finishes.

     ```sh
     aws redshift wait cluster-restored --region eu-west-1 --cluster-identifier <RESTORED_REDSHIFT_CLUSTER_ID>
     ```

     Expected: The command returns with no output once the restore has finished. If it gives up first (exit code 255), run it again.

116. `aws_redshift_cluster.x`: *Read.* Check it is available, note the endpoint and compare row counts.

     ```sh
     aws redshift describe-clusters --region eu-west-1 --cluster-identifier <RESTORED_REDSHIFT_CLUSTER_ID> --query "Clusters[0].[ClusterStatus,Endpoint.Address]"
     ```

     Expected: available and the new endpoint address.

117. `aws_redshift_cluster.x`: Cut over: point the application at the restored copy, then watch error rates.

118. `aws_redshift_cluster.x`: *Change.* Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

     ```sh
     terraform -chdir=envs/prod state rm aws_redshift_cluster.x
     ```

     Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

119. `aws_redshift_cluster.x`: *Change.* Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

     ```sh
     terraform -chdir=envs/prod import aws_redshift_cluster.x <IMPORT_ID>
     ```

     Expected: Terraform reports "Import successful".

120. `aws_redshift_cluster.x`: Change the name in the code to the restored one, and any setting the restore changed.

121. `aws_redshift_cluster.x`: *Read.* Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

     ```sh
     terraform -chdir=envs/prod plan -target=aws_redshift_cluster.x
     ```

     Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

122. `aws_redshift_cluster.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_docdb_cluster.x`: Point the application back at the old cluster. Do this first; it is the only step that restores service. What was written to the restored cluster since the cut-over is not in the old one: copy across what matters.

2. `aws_docdb_cluster.x`: *Change.* Release the address from the restored cluster.

   ```sh
   terraform -chdir=envs/prod state rm aws_docdb_cluster.x
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

3. `aws_docdb_cluster.x`: *Change.* Import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_docdb_cluster.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `aws_dynamodb_table.x`: Point the application back at the old table. Do this first; it is the only step that restores service. What was written to the restored table since the cut-over is not in the old one: copy across what matters.

5. `aws_dynamodb_table.x`: *Change.* Release the address from the restored table.

   ```sh
   terraform -chdir=envs/prod state rm aws_dynamodb_table.x
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

6. `aws_dynamodb_table.x`: *Change.* Import the old table back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_dynamodb_table.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

7. `aws_ebs_volume.x`: *Destroy.* Stop writes to the new volume first, then detach it. It stays, with whatever was written to it.

   ```sh
   aws ec2 detach-volume --region eu-west-1 --volume-id <NEW_VOLUME_ID>
   ```

   Expected: The state is detaching.

8. `aws_ebs_volume.x`: *Read.* Wait until the new volume is detached.

   ```sh
   aws ec2 wait volume-available --region eu-west-1 --volume-ids <NEW_VOLUME_ID>
   ```

   Expected: The command returns with no output once the volume is available. If it gives up first (exit code 255), run it again.

9. `aws_ebs_volume.x`: *Change.* Attach the old volume again.

   ```sh
   aws ec2 attach-volume --region eu-west-1 --volume-id <VOLUME_ID> --instance-id <INSTANCE_ID> --device <DEVICE_NAME>
   ```

   Expected: The state is attaching.

10. `aws_ebs_volume.x`: *Change.* Release the address from the restored volume.

    ```sh
    terraform -chdir=envs/prod state rm aws_ebs_volume.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

11. `aws_ebs_volume.x`: *Change.* Import the old volume back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_ebs_volume.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

12. `aws_efs_file_system.x`: Point the application back at the old file system. Do this first; it is the only step that restores service. What was written to the restored file system since the cut-over is not in the old one: copy across what matters.

13. `aws_efs_file_system.x`: *Change.* Release the address from the restored file system.

    ```sh
    terraform -chdir=envs/prod state rm aws_efs_file_system.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

14. `aws_efs_file_system.x`: *Change.* Import the old file system back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_efs_file_system.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

15. `aws_elasticache_cluster.x`: Point the application back at the old cache cluster. Do this first; it is the only step that restores service. What was written to the restored cache cluster since the cut-over is not in the old one: copy across what matters.

16. `aws_elasticache_cluster.x`: *Change.* Release the address from the restored cache cluster.

    ```sh
    terraform -chdir=envs/prod state rm aws_elasticache_cluster.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

17. `aws_elasticache_cluster.x`: *Change.* Import the old cache cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_elasticache_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

18. `aws_elasticache_replication_group.x`: Point the application back at the old replication group. Do this first; it is the only step that restores service. What was written to the restored replication group since the cut-over is not in the old one: copy across what matters.

19. `aws_elasticache_replication_group.x`: *Change.* Release the address from the restored replication group.

    ```sh
    terraform -chdir=envs/prod state rm aws_elasticache_replication_group.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

20. `aws_elasticache_replication_group.x`: *Change.* Import the old replication group back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_elasticache_replication_group.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

21. `aws_neptune_cluster.x`: Point the application back at the old cluster. Do this first; it is the only step that restores service. What was written to the restored cluster since the cut-over is not in the old one: copy across what matters.

22. `aws_neptune_cluster.x`: *Change.* Release the address from the restored cluster.

    ```sh
    terraform -chdir=envs/prod state rm aws_neptune_cluster.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

23. `aws_neptune_cluster.x`: *Change.* Import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_neptune_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

24. `aws_opensearch_domain.x`: Delete the restored indices by their new names. The originals were not changed.

25. `aws_redshift_cluster.x`: Point the application back at the old cluster. Do this first; it is the only step that restores service. What was written to the restored cluster since the cut-over is not in the old one: copy across what matters.

26. `aws_redshift_cluster.x`: *Change.* Release the address from the restored cluster.

    ```sh
    terraform -chdir=envs/prod state rm aws_redshift_cluster.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

27. `aws_redshift_cluster.x`: *Change.* Import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_redshift_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".
