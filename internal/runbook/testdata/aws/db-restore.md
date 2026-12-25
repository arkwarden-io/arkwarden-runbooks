# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_rds_cluster.reports`
- `aws_rds_cluster.reports_dr`
- `module.db.aws_db_instance.main`
- `module.db_dr.aws_db_instance.replica`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: The live database keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read and write the state; read the root module's resources through its providers
- AWS: `rds:AddRoleToDBCluster`, `rds:AddTagsToResource`, `rds:CreateDBClusterSnapshot`, `rds:CreateDBInstance`, `rds:CreateDBSnapshot`, `rds:DescribeDBClusterSnapshots`, `rds:DescribeDBClusters`, `rds:DescribeDBInstances`, `rds:DescribeDBSnapshots`, `rds:RestoreDBClusterFromSnapshot`, `rds:RestoreDBClusterToPointInTime`, `rds:RestoreDBInstanceFromDBSnapshot`, `rds:RestoreDBInstanceToPointInTime`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BEFORE_RESTORE_SNAPSHOT_ID>` | Name for the safety snapshot of the live database. |
| `<DB_CLUSTER_ID>` | Identifier of the database cluster. |
| `<DB_CLUSTER_PARAMETER_GROUP>` | DB cluster parameter group of the live cluster. A restore otherwise uses the default group. |
| `<DB_INSTANCE_CLASS>` | Instance class for the restored cluster's writer, the same as the live one. |
| `<DB_INSTANCE_ID>` | Identifier of the RDS instance, from the console or `aws rds describe-db-instances`. |
| `<DB_PARAMETER_GROUP>` | DB parameter group of the live database. A restore otherwise uses the default group. |
| `<DB_SUBNET_GROUP>` | DB subnet group of the live database. A restore otherwise uses the default group. |
| `<ENGINE>` | Engine of the live cluster, such as aurora-postgresql, redis or valkey. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<INSTANCE_KEY>` | The index of the instance, inside the brackets: a number for count, such as 0, or a quoted key for for_each, such as "eu". The address is in single quotes, so the quotes of a key stay as written. |
| `<RESTORED_DB_CLUSTER_ID>` | Name for the restored cluster. It must not exist yet. |
| `<RESTORED_DB_INSTANCE_ID>` | Name for the restored instance. It must not exist yet. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SECURITY_GROUP_IDS>` | VPC security group IDs of the live database. A restore otherwise uses the default group. |
| `<SNAPSHOT_ID>` | Snapshot to restore from, taken from the snapshot list. |

## Steps

1. `aws_rds_cluster.reports`: *Read.* Confirm Terraform tracks the cluster you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show aws_rds_cluster.reports
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `aws_db_subnet_group.reports`: *Read.* Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below.

   ```sh
   terraform -chdir=envs/prod state show aws_db_subnet_group.reports
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

3. `aws_rds_cluster_parameter_group.reports`: *Read.* Read the DB cluster parameter group the database uses: its name is the value of `<DB_CLUSTER_PARAMETER_GROUP>` in the restore commands below.

   ```sh
   terraform -chdir=envs/prod state show aws_rds_cluster_parameter_group.reports
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

4. `aws_rds_cluster.reports`: *Read.* Check that backups are on and note the latest restorable time.

   ```sh
   aws rds describe-db-clusters --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime]" --output text
   ```

   Expected: The status is available and a latest restorable time is shown.

5. `aws_rds_cluster.reports`: *Change.* Snapshot the live cluster so the restore can be undone.

   ```sh
   aws rds create-db-cluster-snapshot --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
   ```

   Expected: The cluster snapshot is returned with the status creating.

6. `aws_rds_cluster.reports`: *Change.* Restore to a new cluster at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

   ```sh
   aws rds restore-db-cluster-to-point-in-time --region eu-west-1 --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
   ```

   Expected: The new cluster is returned with the status creating.

7. `aws_rds_cluster.reports`: *Read.* To restore a snapshot instead, list them.

   ```sh
   aws rds describe-db-cluster-snapshots --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusterSnapshots[].[DBClusterSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
   ```

   Expected: A table of cluster snapshots. Choose one marked available from before the damage.

8. `aws_rds_cluster.reports`: *Change.* Restore the chosen snapshot to a new cluster, with the same three settings.

   ```sh
   aws rds restore-db-cluster-from-snapshot --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine <ENGINE> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
   ```

   Expected: The new cluster is returned with the status creating.

9. `aws_rds_cluster.reports`: *Read.* Wait until the new cluster is available.

   ```sh
   aws rds wait db-cluster-available --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID>
   ```

   Expected: The command returns with no output once the cluster is available. If it gives up first (exit code 255), run it again.

10. `aws_rds_cluster.reports`: *Change.* Add a writer: a restored cluster has no instances.

    ```sh
    aws rds create-db-instance --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine <ENGINE>
    ```

    Expected: The writer instance is returned with the status creating.

11. `aws_rds_cluster.reports`: *Read.* Wait until the writer is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

    Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

12. `aws_rds_cluster.reports`: *Read.* Get the cluster endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-clusters --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].Endpoint" --output text
    ```

    Expected: One host name is printed.

13. `aws_rds_cluster.reports`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

14. `aws_rds_cluster.reports`: *Change.* Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_rds_cluster.reports
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

15. `aws_rds_cluster.reports`: *Change.* Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

16. `aws_rds_cluster.reports`: Change the name in the code to the restored one, and any setting the restore changed.

17. `aws_rds_cluster.reports`: *Read.* Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_rds_cluster.reports
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

18. `aws_rds_cluster.reports`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

19. `aws_rds_cluster.reports_dr`: *Read.* Confirm Terraform tracks the cluster you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_rds_cluster.reports_dr
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

20. `aws_db_subnet_group.reports`: *Read.* Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below. It is the only one declared beside the database, but the code does not show the database using it: check that it is the one in use.

    ```sh
    terraform -chdir=envs/prod state show aws_db_subnet_group.reports
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

21. `aws_rds_cluster_parameter_group.reports`: *Read.* Read the DB cluster parameter group the database uses: its name is the value of `<DB_CLUSTER_PARAMETER_GROUP>` in the restore commands below. It is the only one declared beside the database, but the code does not show the database using it: check that it is the one in use.

    ```sh
    terraform -chdir=envs/prod state show aws_rds_cluster_parameter_group.reports
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

22. `aws_rds_cluster.reports_dr`: *Read.* Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-clusters --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

    Expected: The status is available and a latest restorable time is shown.

23. `aws_rds_cluster.reports_dr`: *Change.* Snapshot the live cluster so the restore can be undone.

    ```sh
    aws rds create-db-cluster-snapshot --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

    Expected: The cluster snapshot is returned with the status creating.

24. `aws_rds_cluster.reports_dr`: *Change.* Restore to a new cluster at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

    ```sh
    aws rds restore-db-cluster-to-point-in-time --region eu-west-2 --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
    ```

    Expected: The new cluster is returned with the status creating.

25. `aws_rds_cluster.reports_dr`: *Read.* To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-cluster-snapshots --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusterSnapshots[].[DBClusterSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

    Expected: A table of cluster snapshots. Choose one marked available from before the damage.

26. `aws_rds_cluster.reports_dr`: *Change.* Restore the chosen snapshot to a new cluster, with the same three settings.

    ```sh
    aws rds restore-db-cluster-from-snapshot --region eu-west-2 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine <ENGINE> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
    ```

    Expected: The new cluster is returned with the status creating.

27. `aws_rds_cluster.reports_dr`: *Read.* Wait until the new cluster is available.

    ```sh
    aws rds wait db-cluster-available --region eu-west-2 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID>
    ```

    Expected: The command returns with no output once the cluster is available. If it gives up first (exit code 255), run it again.

28. `aws_rds_cluster.reports_dr`: *Change.* Add a writer: a restored cluster has no instances.

    ```sh
    aws rds create-db-instance --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine <ENGINE>
    ```

    Expected: The writer instance is returned with the status creating.

29. `aws_rds_cluster.reports_dr`: *Read.* Wait until the writer is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

    Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

30. `aws_rds_cluster.reports_dr`: *Read.* Get the cluster endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-clusters --region eu-west-2 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].Endpoint" --output text
    ```

    Expected: One host name is printed.

31. `aws_rds_cluster.reports_dr`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

32. `aws_rds_cluster.reports_dr`: *Change.* Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_rds_cluster.reports_dr
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

33. `aws_rds_cluster.reports_dr`: *Change.* Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports_dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

34. `aws_rds_cluster.reports_dr`: Change the name in the code to the restored one, and any setting the restore changed.

35. `aws_rds_cluster.reports_dr`: *Read.* Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_rds_cluster.reports_dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

36. `aws_rds_cluster.reports_dr`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

37. `module.db.aws_db_instance.main`: *Read.* Confirm Terraform tracks the instance you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_db_instance.main
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

38. `module.db.aws_db_subnet_group.main`: *Read.* Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_db_subnet_group.main
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

39. `module.db.aws_security_group.db`: *Read.* Read the id of this security group; it goes in `<SECURITY_GROUP_IDS>` in the restore commands below, with the ids of any other security groups the database uses.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_security_group.db
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

40. `module.db.aws_db_parameter_group.main`: *Read.* Read the DB parameter group the database uses: its name is the value of `<DB_PARAMETER_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_db_parameter_group.main
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

41. `module.db.aws_db_instance.main`: *Read.* Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

    Expected: The status is available, the retention is above 0 and a latest restorable time is shown.

42. `module.db.aws_db_instance.main`: *Change.* Snapshot the live instance so the restore can be undone.

    ```sh
    aws rds create-db-snapshot --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

    Expected: The snapshot is returned with the status creating.

43. `module.db.aws_db_instance.main`: *Change.* Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults. It is also single-AZ: turn Multi-AZ on if the live one has it.

    ```sh
    aws rds restore-db-instance-to-point-in-time --region eu-west-1 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

    Expected: The new instance is returned with the status creating.

44. `module.db.aws_db_instance.main`: *Read.* To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-snapshots --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

    Expected: A table of snapshots with their times. Choose one marked available from before the damage.

45. `module.db.aws_db_instance.main`: *Change.* Restore the chosen snapshot to a new instance, with the same three settings, and check Multi-AZ.

    ```sh
    aws rds restore-db-instance-from-db-snapshot --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

    Expected: The new instance is returned with the status creating.

46. `module.db.aws_db_instance.main`: *Read.* Wait until the new instance is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

    Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

47. `module.db.aws_db_instance.main`: *Read.* Get its endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
    ```

    Expected: One host name is printed.

48. `module.db.aws_db_instance.main`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

49. `module.db.aws_db_instance.main`: *Change.* Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm module.db.aws_db_instance.main
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

50. `module.db.aws_db_instance.main`: *Change.* Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import module.db.aws_db_instance.main <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

51. `module.db.aws_db_instance.main`: Change the name in the code to the restored one, and any setting the restore changed.

52. `module.db.aws_db_instance.main`: *Read.* Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=module.db.aws_db_instance.main
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

53. `module.db.aws_db_instance.main`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

54. `module.db_dr.aws_db_instance.replica`: This address is declared with count or for_each, directly or through its module call, so it stands for several databases. The Terraform state commands name one instance: replace `<INSTANCE_KEY>` with the index of the one you are restoring, and restore one at a time. The address without an index would release every instance from the state.

55. `module.db_dr.aws_db_instance.replica`: *Read.* Confirm Terraform tracks the instance you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica'
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

56. `module.db_dr.aws_db_instance.replica`: *Read.* Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

    Expected: The status is available, the retention is above 0 and a latest restorable time is shown.

57. `module.db_dr.aws_db_instance.replica`: *Change.* Snapshot the live instance so the restore can be undone.

    ```sh
    aws rds create-db-snapshot --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

    Expected: The snapshot is returned with the status creating.

58. `module.db_dr.aws_db_instance.replica`: *Change.* Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults. It is also single-AZ: turn Multi-AZ on if the live one has it.

    ```sh
    aws rds restore-db-instance-to-point-in-time --region eu-west-2 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

    Expected: The new instance is returned with the status creating.

59. `module.db_dr.aws_db_instance.replica`: *Read.* To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-snapshots --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

    Expected: A table of snapshots with their times. Choose one marked available from before the damage.

60. `module.db_dr.aws_db_instance.replica`: *Change.* Restore the chosen snapshot to a new instance, with the same three settings, and check Multi-AZ.

    ```sh
    aws rds restore-db-instance-from-db-snapshot --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

    Expected: The new instance is returned with the status creating.

61. `module.db_dr.aws_db_instance.replica`: *Read.* Wait until the new instance is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

    Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

62. `module.db_dr.aws_db_instance.replica`: *Read.* Get its endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
    ```

    Expected: One host name is printed.

63. `module.db_dr.aws_db_instance.replica`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

64. `module.db_dr.aws_db_instance.replica`: *Change.* Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica'
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

65. `module.db_dr.aws_db_instance.replica`: *Change.* Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica' <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

66. `module.db_dr.aws_db_instance.replica`: Change the name in the code to the restored one, and any setting the restore changed.

67. `module.db_dr.aws_db_instance.replica`: *Read.* Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=module.db_dr.aws_db_instance.replica
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

68. `module.db_dr.aws_db_instance.replica`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_rds_cluster.reports`: Point the application back at the old cluster. Do this first; it is the only step that restores service. What was written to the restored cluster since the cut-over is not in the old one: copy across what matters.

2. `aws_rds_cluster.reports`: *Change.* Release the address from the restored cluster.

   ```sh
   terraform -chdir=envs/prod state rm aws_rds_cluster.reports
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

3. `aws_rds_cluster.reports`: *Change.* Import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_rds_cluster.reports <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `aws_rds_cluster.reports_dr`: Point the application back at the old cluster. Do this first; it is the only step that restores service. What was written to the restored cluster since the cut-over is not in the old one: copy across what matters.

5. `aws_rds_cluster.reports_dr`: *Change.* Release the address from the restored cluster.

   ```sh
   terraform -chdir=envs/prod state rm aws_rds_cluster.reports_dr
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

6. `aws_rds_cluster.reports_dr`: *Change.* Import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_rds_cluster.reports_dr <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

7. `module.db.aws_db_instance.main`: Point the application back at the old instance. Do this first; it is the only step that restores service. What was written to the restored instance since the cut-over is not in the old one: copy across what matters.

8. `module.db.aws_db_instance.main`: *Change.* Release the address from the restored instance.

   ```sh
   terraform -chdir=envs/prod state rm module.db.aws_db_instance.main
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

9. `module.db.aws_db_instance.main`: *Change.* Import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import module.db.aws_db_instance.main <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

10. `module.db_dr.aws_db_instance.replica`: Point the application back at the old instance. Do this first; it is the only step that restores service. What was written to the restored instance since the cut-over is not in the old one: copy across what matters.

11. `module.db_dr.aws_db_instance.replica`: *Change.* Release the address from the restored instance.

    ```sh
    terraform -chdir=envs/prod state rm 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica'
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

12. `module.db_dr.aws_db_instance.replica`: *Change.* Import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica' <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".
