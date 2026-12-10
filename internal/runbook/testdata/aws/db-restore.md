# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `aws_rds_cluster.reports`
- `aws_rds_cluster.reports_dr`
- `module.db.aws_db_instance.main`
- `module.db_dr.aws_db_instance.replica`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BEFORE_RESTORE_SNAPSHOT_ID>` | Name for the safety snapshot of the live database. |
| `<DB_CLUSTER_ID>` | Identifier of the Aurora or RDS cluster. |
| `<DB_CLUSTER_PARAMETER_GROUP>` | DB cluster parameter group of the live cluster. A restore otherwise uses the default group. |
| `<DB_INSTANCE_CLASS>` | Instance class for the restored cluster's writer, the same as the live one. |
| `<DB_INSTANCE_ID>` | Identifier of the RDS instance, from the console or `aws rds describe-db-instances`. |
| `<DB_PARAMETER_GROUP>` | DB parameter group of the live database. A restore otherwise uses the default group. |
| `<DB_SUBNET_GROUP>` | DB subnet group of the live database. A restore otherwise uses the default group. |
| `<ENGINE>` | Database engine of the cluster, such as aurora-postgresql. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<INSTANCE_KEY>` | The index of the instance, inside the brackets: a number for count, such as 0, or a quoted key for for_each, such as "eu". The address is in single quotes, so the quotes of a key stay as written. |
| `<RESTORED_DB_CLUSTER_ID>` | Name for the restored cluster. It must not exist yet. |
| `<RESTORED_DB_INSTANCE_ID>` | Name for the restored instance. It must not exist yet. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SECURITY_GROUP_IDS>` | VPC security group IDs of the live database. A restore otherwise uses the default group. |
| `<SNAPSHOT_ID>` | Snapshot to restore from, taken from the snapshot list. |

## Steps

1. `aws_rds_cluster.reports`: Confirm Terraform tracks the cluster you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show aws_rds_cluster.reports
   ```

2. `aws_db_subnet_group.reports`: Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below.

   ```sh
   terraform -chdir=envs/prod state show aws_db_subnet_group.reports
   ```

3. `aws_rds_cluster_parameter_group.reports`: Read the DB cluster parameter group the database uses: its name is the value of `<DB_CLUSTER_PARAMETER_GROUP>` in the restore commands below.

   ```sh
   terraform -chdir=envs/prod state show aws_rds_cluster_parameter_group.reports
   ```

4. `aws_rds_cluster.reports`: Check that backups are on and note the latest restorable time.

   ```sh
   aws rds describe-db-clusters --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime]" --output text
   ```

5. `aws_rds_cluster.reports`: Snapshot the live cluster so the restore can be undone.

   ```sh
   aws rds create-db-cluster-snapshot --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
   ```

6. `aws_rds_cluster.reports`: Restore to a new cluster at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

   ```sh
   aws rds restore-db-cluster-to-point-in-time --region eu-west-1 --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
   ```

7. `aws_rds_cluster.reports`: To restore a snapshot instead, list them.

   ```sh
   aws rds describe-db-cluster-snapshots --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusterSnapshots[].[DBClusterSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
   ```

8. `aws_rds_cluster.reports`: Restore the chosen snapshot to a new cluster, with the same three settings.

   ```sh
   aws rds restore-db-cluster-from-snapshot --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine <ENGINE> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
   ```

9. `aws_rds_cluster.reports`: Wait until the new cluster is available.

   ```sh
   aws rds wait db-cluster-available --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID>
   ```

10. `aws_rds_cluster.reports`: Add a writer: a restored cluster has no instances.

    ```sh
    aws rds create-db-instance --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine <ENGINE>
    ```

11. `aws_rds_cluster.reports`: Wait until the writer is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

12. `aws_rds_cluster.reports`: Get the cluster endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-clusters --region eu-west-1 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].Endpoint" --output text
    ```

13. `aws_rds_cluster.reports`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

14. `aws_rds_cluster.reports`: Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_rds_cluster.reports
    ```

15. `aws_rds_cluster.reports`: Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports <IMPORT_ID>
    ```

16. `aws_rds_cluster.reports`: Change the name in the code to the restored one, and any setting the restore changed.

17. `aws_rds_cluster.reports`: Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_rds_cluster.reports
    ```

18. `aws_rds_cluster.reports`: Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

19. `aws_rds_cluster.reports`: Rollback: point the application back at the old cluster's endpoint. Do this first; it is the only step that restores service.

20. `aws_rds_cluster.reports`: Rollback: release the address from the restored cluster.

    ```sh
    terraform -chdir=envs/prod state rm aws_rds_cluster.reports
    ```

21. `aws_rds_cluster.reports`: Rollback: import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports <IMPORT_ID>
    ```

22. `aws_rds_cluster.reports_dr`: Confirm Terraform tracks the cluster you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show aws_rds_cluster.reports_dr
    ```

23. `aws_db_subnet_group.reports`: Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below. It is the only one declared beside the database, but the code does not show the database using it: check that it is the one in use.

    ```sh
    terraform -chdir=envs/prod state show aws_db_subnet_group.reports
    ```

24. `aws_rds_cluster_parameter_group.reports`: Read the DB cluster parameter group the database uses: its name is the value of `<DB_CLUSTER_PARAMETER_GROUP>` in the restore commands below. It is the only one declared beside the database, but the code does not show the database using it: check that it is the one in use.

    ```sh
    terraform -chdir=envs/prod state show aws_rds_cluster_parameter_group.reports
    ```

25. `aws_rds_cluster.reports_dr`: Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-clusters --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

26. `aws_rds_cluster.reports_dr`: Snapshot the live cluster so the restore can be undone.

    ```sh
    aws rds create-db-cluster-snapshot --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

27. `aws_rds_cluster.reports_dr`: Restore to a new cluster at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

    ```sh
    aws rds restore-db-cluster-to-point-in-time --region eu-west-2 --source-db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --restore-to-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
    ```

28. `aws_rds_cluster.reports_dr`: To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-cluster-snapshots --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusterSnapshots[].[DBClusterSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

29. `aws_rds_cluster.reports_dr`: Restore the chosen snapshot to a new cluster, with the same three settings.

    ```sh
    aws rds restore-db-cluster-from-snapshot --region eu-west-2 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --snapshot-identifier <SNAPSHOT_ID> --engine <ENGINE> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-cluster-parameter-group-name <DB_CLUSTER_PARAMETER_GROUP>
    ```

30. `aws_rds_cluster.reports_dr`: Wait until the new cluster is available.

    ```sh
    aws rds wait db-cluster-available --region eu-west-2 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID>
    ```

31. `aws_rds_cluster.reports_dr`: Add a writer: a restored cluster has no instances.

    ```sh
    aws rds create-db-instance --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --db-instance-class <DB_INSTANCE_CLASS> --engine <ENGINE>
    ```

32. `aws_rds_cluster.reports_dr`: Wait until the writer is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

33. `aws_rds_cluster.reports_dr`: Get the cluster endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-clusters --region eu-west-2 --db-cluster-identifier <RESTORED_DB_CLUSTER_ID> --query "DBClusters[0].Endpoint" --output text
    ```

34. `aws_rds_cluster.reports_dr`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

35. `aws_rds_cluster.reports_dr`: Terraform: release the address from the old cluster. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_rds_cluster.reports_dr
    ```

36. `aws_rds_cluster.reports_dr`: Import the restored cluster under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports_dr <IMPORT_ID>
    ```

37. `aws_rds_cluster.reports_dr`: Change the name in the code to the restored one, and any setting the restore changed.

38. `aws_rds_cluster.reports_dr`: Plan: expect no changes. A diff means the code and the restored cluster disagree: fix the code, not the cluster.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_rds_cluster.reports_dr
    ```

39. `aws_rds_cluster.reports_dr`: Terraform: plan the whole root module. The targeted plan above hides what depends on the cluster, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

40. `aws_rds_cluster.reports_dr`: Rollback: point the application back at the old cluster's endpoint. Do this first; it is the only step that restores service.

41. `aws_rds_cluster.reports_dr`: Rollback: release the address from the restored cluster.

    ```sh
    terraform -chdir=envs/prod state rm aws_rds_cluster.reports_dr
    ```

42. `aws_rds_cluster.reports_dr`: Rollback: import the old cluster back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports_dr <IMPORT_ID>
    ```

43. `module.db.aws_db_instance.main`: Confirm Terraform tracks the instance you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_db_instance.main
    ```

44. `module.db.aws_db_subnet_group.main`: Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_db_subnet_group.main
    ```

45. `module.db.aws_security_group.db`: Read the id of this security group; it goes in `<SECURITY_GROUP_IDS>` in the restore commands below, with the ids of any other security groups the database uses.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_security_group.db
    ```

46. `module.db.aws_db_parameter_group.main`: Read the DB parameter group the database uses: its name is the value of `<DB_PARAMETER_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.db.aws_db_parameter_group.main
    ```

47. `module.db.aws_db_instance.main`: Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

48. `module.db.aws_db_instance.main`: Snapshot the live instance so the restore can be undone.

    ```sh
    aws rds create-db-snapshot --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

49. `module.db.aws_db_instance.main`: Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

    ```sh
    aws rds restore-db-instance-to-point-in-time --region eu-west-1 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

50. `module.db.aws_db_instance.main`: To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-snapshots --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

51. `module.db.aws_db_instance.main`: Restore the chosen snapshot to a new instance, with the same three settings.

    ```sh
    aws rds restore-db-instance-from-db-snapshot --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

52. `module.db.aws_db_instance.main`: Wait until the new instance is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

53. `module.db.aws_db_instance.main`: Get its endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
    ```

54. `module.db.aws_db_instance.main`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

55. `module.db.aws_db_instance.main`: Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm module.db.aws_db_instance.main
    ```

56. `module.db.aws_db_instance.main`: Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import module.db.aws_db_instance.main <IMPORT_ID>
    ```

57. `module.db.aws_db_instance.main`: Change the name in the code to the restored one, and any setting the restore changed.

58. `module.db.aws_db_instance.main`: Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=module.db.aws_db_instance.main
    ```

59. `module.db.aws_db_instance.main`: Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

60. `module.db.aws_db_instance.main`: Rollback: point the application back at the old instance's endpoint. Do this first; it is the only step that restores service.

61. `module.db.aws_db_instance.main`: Rollback: release the address from the restored instance.

    ```sh
    terraform -chdir=envs/prod state rm module.db.aws_db_instance.main
    ```

62. `module.db.aws_db_instance.main`: Rollback: import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import module.db.aws_db_instance.main <IMPORT_ID>
    ```

63. `module.db_dr.aws_db_instance.replica`: This address is declared with count or for_each, directly or through its module call, so it stands for several databases. The Terraform state commands name one instance: replace `<INSTANCE_KEY>` with the index of the one you are restoring, and restore one at a time. The address without an index would release every instance from the state.

64. `module.db_dr.aws_db_instance.replica`: Confirm Terraform tracks the instance you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica'
    ```

65. `module.db_dr.aws_db_instance.replica`: Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

66. `module.db_dr.aws_db_instance.replica`: Snapshot the live instance so the restore can be undone.

    ```sh
    aws rds create-db-snapshot --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

67. `module.db_dr.aws_db_instance.replica`: Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

    ```sh
    aws rds restore-db-instance-to-point-in-time --region eu-west-2 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

68. `module.db_dr.aws_db_instance.replica`: To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-snapshots --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

69. `module.db_dr.aws_db_instance.replica`: Restore the chosen snapshot to a new instance, with the same three settings.

    ```sh
    aws rds restore-db-instance-from-db-snapshot --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

70. `module.db_dr.aws_db_instance.replica`: Wait until the new instance is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

71. `module.db_dr.aws_db_instance.replica`: Get its endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
    ```

72. `module.db_dr.aws_db_instance.replica`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

73. `module.db_dr.aws_db_instance.replica`: Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica'
    ```

74. `module.db_dr.aws_db_instance.replica`: Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica' <IMPORT_ID>
    ```

75. `module.db_dr.aws_db_instance.replica`: Change the name in the code to the restored one, and any setting the restore changed.

76. `module.db_dr.aws_db_instance.replica`: Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=module.db_dr.aws_db_instance.replica
    ```

77. `module.db_dr.aws_db_instance.replica`: Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

78. `module.db_dr.aws_db_instance.replica`: Rollback: point the application back at the old instance's endpoint. Do this first; it is the only step that restores service.

79. `module.db_dr.aws_db_instance.replica`: Rollback: release the address from the restored instance.

    ```sh
    terraform -chdir=envs/prod state rm 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica'
    ```

80. `module.db_dr.aws_db_instance.replica`: Rollback: import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica' <IMPORT_ID>
    ```
