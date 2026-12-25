# Decommission a resource

Find what refers to it, back it up, then either take it out of Terraform and keep it, or destroy it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_autoscaling_group.web`
- `aws_docdb_cluster.x`
- `aws_dynamodb_table.x`
- `aws_ebs_volume.x`
- `aws_ecs_service.api`
- `aws_efs_file_system.x`
- `aws_elasticache_cluster.x`
- `aws_elasticache_replication_group.x`
- `aws_instance.x`
- `aws_lambda_function.x`
- `aws_neptune_cluster.x`
- `aws_opensearch_domain.x`
- `aws_rds_cluster.reports`
- `aws_rds_cluster.reports_dr`
- `aws_redshift_cluster.x`
- `aws_s3_bucket.assets`
- `aws_s3_bucket.logs["audit"]`
- `module.db.aws_db_instance.main`
- `module.db_dr.aws_db_instance.replica`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Keeping the resource changes nothing for the service. Destroying it breaks whatever still uses it, and cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- AWS: `autoscaling:DescribeAutoScalingGroups`, `backup:DescribeBackupJob`, `backup:StartBackupJob`, `dynamodb:CreateBackup`, `dynamodb:ListBackups`, `ec2:CreateImage`, `ec2:CreateSnapshot`, `ec2:DescribeImages`, `ec2:DescribeSnapshots`, `ecs:DescribeServices`, `elasticache:CreateSnapshot`, `elasticache:DescribeSnapshots`, `es:DescribeDomain`, `iam:PassRole` (on the backup role), `lambda:GetFunction`, `rds:AddTagsToResource`, `rds:CreateDBClusterSnapshot`, `rds:CreateDBSnapshot`, `rds:DescribeDBClusterSnapshots`, `rds:DescribeDBSnapshots`, `redshift:CreateClusterSnapshot`, `redshift:DescribeClusterSnapshots`, `s3:GetObject`, `s3:ListBucket`
- This machine: Read the repository

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ASG_NAME>` | Name of the Auto Scaling group. |
| `<BACKUP_DIR>` | Local directory for the copy, with enough free space. Keep it private. |
| `<BACKUP_JOB_ID>` | Job ID that start-backup-job returned. |
| `<BACKUP_NAME>` | Name for the backup. |
| `<BACKUP_ROLE_ARN>` | ARN of the IAM role AWS Backup uses. |
| `<BACKUP_VAULT_NAME>` | Name of the backup vault. |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<CACHE_CLUSTER_ID>` | ID of the live cache cluster. |
| `<CONFIG_BACKUP_FILE>` | File for the saved settings. It can hold environment variables: keep it private and out of the repository. |
| `<DB_CLUSTER_ID>` | Identifier of the database cluster. |
| `<DB_INSTANCE_ID>` | Identifier of the RDS instance, from the console or `aws rds describe-db-instances`. |
| `<DESCRIPTION>` | A short description, in quotes. |
| `<DOMAIN_NAME>` | Name of the search domain. |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<FILE_SYSTEM_ARN>` | ARN of the file system. |
| `<FINAL_SNAPSHOT_ID>` | Name for the last snapshot before removal. |
| `<FUNCTION_NAME>` | Name of the function. |
| `<IMAGE_ID>` | ID of the image that create-image returned. |
| `<IMAGE_NAME>` | Name for the image. It must not exist yet. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<INSTANCE_ID>` | ID of the virtual machine instance. |
| `<INSTANCE_KEY>` | The index of the instance, inside the brackets: a number for count, such as 0, or a quoted key for for_each, such as "eu". The address is in single quotes, so the quotes of a key stay as written. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<REDSHIFT_CLUSTER_ID>` | Identifier of the live data warehouse cluster. |
| `<REPLICATION_GROUP_ID>` | ID of the live replication group. |
| `<SAFETY_SNAPSHOT_ID>` | Name for the backup you take before changing anything. It must not exist yet. |
| `<SEARCH_NAME>` | The resource's name in the cloud, as applications would write it. |
| `<TABLE_NAME>` | Name of the live table. |
| `<VOLUME_ID>` | ID of the live volume. |

## Steps

1. `aws_autoscaling_group.web`: *Read.* Confirm Terraform tracks the resource you are about to remove.

   ```sh
   terraform -chdir=envs/prod state show aws_autoscaling_group.web
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `aws_autoscaling_group.web`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

3. `aws_autoscaling_group.web`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

   ```sh
   git grep -n <SEARCH_NAME>
   ```

   Expected: Each line that names it, with the file and line number. No output means no match in this repository.

4. `aws_autoscaling_group.web`: *Read.* Back up: save the group's settings. Data on its instances is lost with them.

   ```sh
   aws autoscaling describe-auto-scaling-groups --region eu-west-1 --auto-scaling-group-names <ASG_NAME> > <CONFIG_BACKUP_FILE>
   ```

   Expected: The command returns with no output.

5. `aws_autoscaling_group.web`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

6. `aws_autoscaling_group.web`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

7. `aws_autoscaling_group.web`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

8. `aws_autoscaling_group.web`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

9. `aws_autoscaling_group.web`: *Read.* Check the address is no longer listed.

   ```sh
   terraform -chdir=envs/prod state list
   ```

   Expected: One address per line.

10. `aws_autoscaling_group.web`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

11. `aws_docdb_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_docdb_cluster.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

12. `aws_docdb_cluster.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

13. `aws_docdb_cluster.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

14. `aws_docdb_cluster.x`: *Change.* Back up: take a last cluster snapshot.

    ```sh
    aws docdb create-db-cluster-snapshot --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The cluster snapshot is returned with the status creating.

15. `aws_docdb_cluster.x`: *Read.* Check it is available.

    ```sh
    aws docdb describe-db-cluster-snapshots --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID>
    ```

    Expected: The cluster snapshots with their times and status.

16. `aws_docdb_cluster.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

17. `aws_docdb_cluster.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

18. `aws_docdb_cluster.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

19. `aws_docdb_cluster.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

20. `aws_docdb_cluster.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

21. `aws_docdb_cluster.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

22. `aws_dynamodb_table.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_dynamodb_table.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

23. `aws_dynamodb_table.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

24. `aws_dynamodb_table.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

25. `aws_dynamodb_table.x`: *Change.* Back up: take an on-demand backup. It outlives the table.

    ```sh
    aws dynamodb create-backup --region eu-west-1 --table-name <TABLE_NAME> --backup-name <BACKUP_NAME>
    ```

    Expected: The backup's ARN is returned, with the status CREATING or AVAILABLE.

26. `aws_dynamodb_table.x`: *Read.* Check it is AVAILABLE.

    ```sh
    aws dynamodb list-backups --region eu-west-1 --table-name <TABLE_NAME>
    ```

    Expected: The backups with their ARNs, times and status.

27. `aws_dynamodb_table.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

28. `aws_dynamodb_table.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

29. `aws_dynamodb_table.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

30. `aws_dynamodb_table.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

31. `aws_dynamodb_table.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

32. `aws_dynamodb_table.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

33. `aws_ebs_volume.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_ebs_volume.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

34. `aws_ebs_volume.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

35. `aws_ebs_volume.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

36. `aws_ebs_volume.x`: *Change.* Back up: take a last snapshot.

    ```sh
    aws ec2 create-snapshot --region eu-west-1 --volume-id <VOLUME_ID> --description <DESCRIPTION>
    ```

    Expected: A SnapshotId is returned with the state pending. Note it.

37. `aws_ebs_volume.x`: *Read.* Wait until it is complete. `<SAFETY_SNAPSHOT_ID>` here is the ID the last command returned.

    ```sh
    aws ec2 wait snapshot-completed --region eu-west-1 --snapshot-ids <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The command returns with no output once the snapshot is complete. If it gives up first (exit code 255), run it again.

38. `aws_ebs_volume.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

39. `aws_ebs_volume.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

40. `aws_ebs_volume.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

41. `aws_ebs_volume.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

42. `aws_ebs_volume.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

43. `aws_ebs_volume.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

44. `aws_ecs_service.api`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_ecs_service.api
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

45. `aws_ecs_service.api`: The code shows these referring to it: `aws_appautoscaling_target.api`. Change or remove each one first, in the same change or an earlier one.

46. `aws_ecs_service.api`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

47. `aws_ecs_service.api`: *Read.* Back up: save the service's settings.

    ```sh
    aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> > <CONFIG_BACKUP_FILE>
    ```

    Expected: The command returns with no output.

48. `aws_ecs_service.api`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

49. `aws_ecs_service.api`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

50. `aws_ecs_service.api`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

51. `aws_ecs_service.api`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

52. `aws_ecs_service.api`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

53. `aws_ecs_service.api`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

54. `aws_efs_file_system.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_efs_file_system.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

55. `aws_efs_file_system.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

56. `aws_efs_file_system.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

57. `aws_efs_file_system.x`: *Change.* Back up: start an AWS Backup job.

    ```sh
    aws backup start-backup-job --region eu-west-1 --backup-vault-name <BACKUP_VAULT_NAME> --resource-arn <FILE_SYSTEM_ARN> --iam-role-arn <BACKUP_ROLE_ARN>
    ```

    Expected: A BackupJobId is returned.

58. `aws_efs_file_system.x`: *Read.* Check it completes.

    ```sh
    aws backup describe-backup-job --region eu-west-1 --backup-job-id <BACKUP_JOB_ID>
    ```

    Expected: COMPLETED is shown. If it still says RUNNING, run it again before going on.

59. `aws_efs_file_system.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

60. `aws_efs_file_system.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

61. `aws_efs_file_system.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

62. `aws_efs_file_system.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

63. `aws_efs_file_system.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

64. `aws_efs_file_system.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

65. `aws_elasticache_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_elasticache_cluster.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

66. `aws_elasticache_cluster.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

67. `aws_elasticache_cluster.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

68. `aws_elasticache_cluster.x`: *Change.* Back up: take a snapshot. Memcached has none.

    ```sh
    aws elasticache create-snapshot --region eu-west-1 --cache-cluster-id <CACHE_CLUSTER_ID> --snapshot-name <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The snapshot is returned with the status creating.

69. `aws_elasticache_cluster.x`: *Read.* Check it is available.

    ```sh
    aws elasticache describe-snapshots --region eu-west-1 --cache-cluster-id <CACHE_CLUSTER_ID>
    ```

    Expected: The snapshots with their names, times and status.

70. `aws_elasticache_cluster.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

71. `aws_elasticache_cluster.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

72. `aws_elasticache_cluster.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

73. `aws_elasticache_cluster.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

74. `aws_elasticache_cluster.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

75. `aws_elasticache_cluster.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

76. `aws_elasticache_replication_group.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_elasticache_replication_group.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

77. `aws_elasticache_replication_group.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

78. `aws_elasticache_replication_group.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

79. `aws_elasticache_replication_group.x`: *Change.* Back up: take a snapshot. Memcached has none.

    ```sh
    aws elasticache create-snapshot --region eu-west-1 --replication-group-id <REPLICATION_GROUP_ID> --snapshot-name <SAFETY_SNAPSHOT_ID>
    ```

    Expected: The snapshot is returned with the status creating.

80. `aws_elasticache_replication_group.x`: *Read.* Check it is available.

    ```sh
    aws elasticache describe-snapshots --region eu-west-1 --replication-group-id <REPLICATION_GROUP_ID>
    ```

    Expected: The snapshots with their names, times and status.

81. `aws_elasticache_replication_group.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

82. `aws_elasticache_replication_group.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

83. `aws_elasticache_replication_group.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

84. `aws_elasticache_replication_group.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

85. `aws_elasticache_replication_group.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

86. `aws_elasticache_replication_group.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

87. `aws_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

88. `aws_instance.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

89. `aws_instance.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

90. `aws_instance.x`: *Change.* Back up: make an image. It snapshots the attached volumes and reboots the instance.

    ```sh
    aws ec2 create-image --region eu-west-1 --instance-id <INSTANCE_ID> --name <IMAGE_NAME>
    ```

    Expected: An ImageId is returned. Note it.

91. `aws_instance.x`: *Read.* Wait until it is available.

    ```sh
    aws ec2 wait image-available --region eu-west-1 --image-ids <IMAGE_ID>
    ```

    Expected: The command returns with no output once the image is available. If it gives up first (exit code 255), run it again.

92. `aws_instance.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

93. `aws_instance.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

94. `aws_instance.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

95. `aws_instance.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

96. `aws_instance.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

97. `aws_instance.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

98. `aws_lambda_function.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show aws_lambda_function.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

99. `aws_lambda_function.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

100. `aws_lambda_function.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

101. `aws_lambda_function.x`: *Read.* Back up: save the settings and the link to the code. The link expires within minutes: download the package now.

     ```sh
     aws lambda get-function --region eu-west-1 --function-name <FUNCTION_NAME> > <CONFIG_BACKUP_FILE>
     ```

     Expected: The command returns with no output.

102. `aws_lambda_function.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

103. `aws_lambda_function.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

104. `aws_lambda_function.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

105. `aws_lambda_function.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

106. `aws_lambda_function.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

107. `aws_lambda_function.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

108. `aws_neptune_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show aws_neptune_cluster.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

109. `aws_neptune_cluster.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

110. `aws_neptune_cluster.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

111. `aws_neptune_cluster.x`: *Change.* Back up: take a last cluster snapshot.

     ```sh
     aws neptune create-db-cluster-snapshot --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <SAFETY_SNAPSHOT_ID>
     ```

     Expected: The cluster snapshot is returned with the status creating.

112. `aws_neptune_cluster.x`: *Read.* Check it is available.

     ```sh
     aws neptune describe-db-cluster-snapshots --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID>
     ```

     Expected: The cluster snapshots with their times and status.

113. `aws_neptune_cluster.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

114. `aws_neptune_cluster.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

115. `aws_neptune_cluster.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

116. `aws_neptune_cluster.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

117. `aws_neptune_cluster.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

118. `aws_neptune_cluster.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

119. `aws_opensearch_domain.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show aws_opensearch_domain.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

120. `aws_opensearch_domain.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

121. `aws_opensearch_domain.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

122. `aws_opensearch_domain.x`: Back up: take a manual snapshot into your own repository (`PUT _snapshot/<repository>/<name>`), sent as a signed request, and check it succeeded. Automated snapshots are deleted with the domain.

123. `aws_opensearch_domain.x`: *Read.* Note the version and endpoint.

     ```sh
     aws opensearch describe-domain --region eu-west-1 --domain-name <DOMAIN_NAME> --query "DomainStatus.[Processing,EngineVersion,Endpoint,Endpoints]"
     ```

     Expected: Whether a change is in progress, the engine version and the endpoint.

124. `aws_opensearch_domain.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

125. `aws_opensearch_domain.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

126. `aws_opensearch_domain.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

127. `aws_opensearch_domain.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

128. `aws_opensearch_domain.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

129. `aws_opensearch_domain.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

130. `aws_rds_cluster.reports`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show aws_rds_cluster.reports
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

131. `aws_rds_cluster.reports`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

132. `aws_rds_cluster.reports`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

133. `aws_rds_cluster.reports`: *Change.* Back up: take a last cluster snapshot. A manual snapshot outlives the cluster.

     ```sh
     aws rds create-db-cluster-snapshot --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The cluster snapshot is returned with the status creating.

134. `aws_rds_cluster.reports`: *Read.* Wait until it is available.

     ```sh
     aws rds wait db-cluster-snapshot-available --region eu-west-1 --db-cluster-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The command returns with no output once the snapshot is available. If it gives up first (exit code 255), run it again.

135. `aws_rds_cluster.reports`: An RDS or Aurora destroy fails unless the state holds `skip_final_snapshot = true` or a `final_snapshot_identifier`: to destroy it, apply that change on its own first.

136. `aws_rds_cluster.reports`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

137. `aws_rds_cluster.reports`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

138. `aws_rds_cluster.reports`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

139. `aws_rds_cluster.reports`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

140. `aws_rds_cluster.reports`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

141. `aws_rds_cluster.reports`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

142. `aws_rds_cluster.reports_dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show aws_rds_cluster.reports_dr
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

143. `aws_rds_cluster.reports_dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

144. `aws_rds_cluster.reports_dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

145. `aws_rds_cluster.reports_dr`: *Change.* Back up: take a last cluster snapshot. A manual snapshot outlives the cluster.

     ```sh
     aws rds create-db-cluster-snapshot --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --db-cluster-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The cluster snapshot is returned with the status creating.

146. `aws_rds_cluster.reports_dr`: *Read.* Wait until it is available.

     ```sh
     aws rds wait db-cluster-snapshot-available --region eu-west-2 --db-cluster-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The command returns with no output once the snapshot is available. If it gives up first (exit code 255), run it again.

147. `aws_rds_cluster.reports_dr`: An RDS or Aurora destroy fails unless the state holds `skip_final_snapshot = true` or a `final_snapshot_identifier`: to destroy it, apply that change on its own first.

148. `aws_rds_cluster.reports_dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

149. `aws_rds_cluster.reports_dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

150. `aws_rds_cluster.reports_dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

151. `aws_rds_cluster.reports_dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

152. `aws_rds_cluster.reports_dr`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

153. `aws_rds_cluster.reports_dr`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

154. `aws_redshift_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show aws_redshift_cluster.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

155. `aws_redshift_cluster.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

156. `aws_redshift_cluster.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

157. `aws_redshift_cluster.x`: *Change.* Back up: take a last manual snapshot.

     ```sh
     aws redshift create-cluster-snapshot --region eu-west-1 --cluster-identifier <REDSHIFT_CLUSTER_ID> --snapshot-identifier <SAFETY_SNAPSHOT_ID>
     ```

     Expected: The snapshot is returned with the status creating.

158. `aws_redshift_cluster.x`: *Read.* Wait until it is available.

     ```sh
     aws redshift wait snapshot-available --region eu-west-1 --snapshot-identifier <SAFETY_SNAPSHOT_ID>
     ```

     Expected: The command returns with no output once the snapshot is available. If it gives up first (exit code 255), run it again.

159. `aws_redshift_cluster.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

160. `aws_redshift_cluster.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

161. `aws_redshift_cluster.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

162. `aws_redshift_cluster.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

163. `aws_redshift_cluster.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

164. `aws_redshift_cluster.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

165. `aws_s3_bucket.assets`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show aws_s3_bucket.assets
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

166. `aws_s3_bucket.assets`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

167. `aws_s3_bucket.assets`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

168. `aws_s3_bucket.assets`: *Read.* Back up: copy the current objects. Older versions are not copied by this.

     ```sh
     aws s3 sync s3://<BUCKET_NAME> <BACKUP_DIR> --region eu-west-1
     ```

     Expected: One line per downloaded object, and no error.

169. `aws_s3_bucket.assets`: A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.

170. `aws_s3_bucket.assets`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

171. `aws_s3_bucket.assets`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

172. `aws_s3_bucket.assets`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

173. `aws_s3_bucket.assets`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

174. `aws_s3_bucket.assets`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

175. `aws_s3_bucket.assets`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

176. `aws_s3_bucket.logs["audit"]`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show 'aws_s3_bucket.logs["audit"]'
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

177. `aws_s3_bucket.logs["audit"]`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

178. `aws_s3_bucket.logs["audit"]`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

179. `aws_s3_bucket.logs["audit"]`: *Read.* Back up: copy the current objects. Older versions are not copied by this.

     ```sh
     aws s3 sync s3://<BUCKET_NAME> <BACKUP_DIR> --region eu-west-1
     ```

     Expected: One line per downloaded object, and no error.

180. `aws_s3_bucket.logs["audit"]`: A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.

181. `aws_s3_bucket.logs["audit"]`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

182. `aws_s3_bucket.logs["audit"]`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

183. `aws_s3_bucket.logs["audit"]`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

184. `aws_s3_bucket.logs["audit"]`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

185. `aws_s3_bucket.logs["audit"]`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

186. `aws_s3_bucket.logs["audit"]`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

187. `module.db.aws_db_instance.main`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show module.db.aws_db_instance.main
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

188. `module.db.aws_db_instance.main`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

189. `module.db.aws_db_instance.main`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

190. `module.db.aws_db_instance.main`: *Change.* Back up: take a last snapshot. A manual snapshot outlives the instance.

     ```sh
     aws rds create-db-snapshot --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The snapshot is returned with the status creating.

191. `module.db.aws_db_instance.main`: *Read.* Wait until it is available.

     ```sh
     aws rds wait db-snapshot-available --region eu-west-1 --db-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The command returns with no output once the snapshot is available. If it gives up first (exit code 255), run it again.

192. `module.db.aws_db_instance.main`: An RDS or Aurora destroy fails unless the state holds `skip_final_snapshot = true` or a `final_snapshot_identifier`: to destroy it, apply that change on its own first.

193. `module.db.aws_db_instance.main`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

194. `module.db.aws_db_instance.main`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

195. `module.db.aws_db_instance.main`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

196. `module.db.aws_db_instance.main`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

197. `module.db.aws_db_instance.main`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

198. `module.db.aws_db_instance.main`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

199. `module.db_dr.aws_db_instance.replica`: This address is declared with count or for_each, directly or through its module call. The state commands name one instance: replace `<INSTANCE_KEY>` with its index. Removing the block removes every instance.

200. `module.db_dr.aws_db_instance.replica`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica'
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

201. `module.db_dr.aws_db_instance.replica`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

202. `module.db_dr.aws_db_instance.replica`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

203. `module.db_dr.aws_db_instance.replica`: *Change.* Back up: take a last snapshot. A manual snapshot outlives the instance.

     ```sh
     aws rds create-db-snapshot --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The snapshot is returned with the status creating.

204. `module.db_dr.aws_db_instance.replica`: *Read.* Wait until it is available.

     ```sh
     aws rds wait db-snapshot-available --region eu-west-2 --db-snapshot-identifier <FINAL_SNAPSHOT_ID>
     ```

     Expected: The command returns with no output once the snapshot is available. If it gives up first (exit code 255), run it again.

205. `module.db_dr.aws_db_instance.replica`: An RDS or Aurora destroy fails unless the state holds `skip_final_snapshot = true` or a `final_snapshot_identifier`: to destroy it, apply that change on its own first.

206. `module.db_dr.aws_db_instance.replica`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

207. `module.db_dr.aws_db_instance.replica`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

208. `module.db_dr.aws_db_instance.replica`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

209. `module.db_dr.aws_db_instance.replica`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

210. `module.db_dr.aws_db_instance.replica`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

211. `module.db_dr.aws_db_instance.replica`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_autoscaling_group.web`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_autoscaling_group.web <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

2. `aws_autoscaling_group.web`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

3. `aws_docdb_cluster.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_docdb_cluster.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `aws_docdb_cluster.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

5. `aws_dynamodb_table.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_dynamodb_table.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

6. `aws_dynamodb_table.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

7. `aws_ebs_volume.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_ebs_volume.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

8. `aws_ebs_volume.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

9. `aws_ecs_service.api`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_ecs_service.api <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

10. `aws_ecs_service.api`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

11. `aws_efs_file_system.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_efs_file_system.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

12. `aws_efs_file_system.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

13. `aws_elasticache_cluster.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_elasticache_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

14. `aws_elasticache_cluster.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

15. `aws_elasticache_replication_group.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_elasticache_replication_group.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

16. `aws_elasticache_replication_group.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

17. `aws_instance.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

18. `aws_instance.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

19. `aws_lambda_function.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_lambda_function.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

20. `aws_lambda_function.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

21. `aws_neptune_cluster.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_neptune_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

22. `aws_neptune_cluster.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

23. `aws_opensearch_domain.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_opensearch_domain.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

24. `aws_opensearch_domain.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

25. `aws_rds_cluster.reports`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

26. `aws_rds_cluster.reports`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

27. `aws_rds_cluster.reports_dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_rds_cluster.reports_dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

28. `aws_rds_cluster.reports_dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

29. `aws_redshift_cluster.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_redshift_cluster.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

30. `aws_redshift_cluster.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

31. `aws_s3_bucket.assets`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_s3_bucket.assets <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

32. `aws_s3_bucket.assets`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

33. `aws_s3_bucket.logs["audit"]`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import 'aws_s3_bucket.logs["audit"]' <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

34. `aws_s3_bucket.logs["audit"]`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

35. `module.db.aws_db_instance.main`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import module.db.aws_db_instance.main <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

36. `module.db.aws_db_instance.main`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

37. `module.db_dr.aws_db_instance.replica`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import 'module.db_dr[<INSTANCE_KEY>].aws_db_instance.replica' <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

38. `module.db_dr.aws_db_instance.replica`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.
