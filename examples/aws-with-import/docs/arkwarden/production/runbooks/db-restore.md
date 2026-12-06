# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `aws_db_instance.replica`
- `module.database.aws_db_instance.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BEFORE_RESTORE_SNAPSHOT_ID>` | Name for the safety snapshot of the live database. |
| `<DB_INSTANCE_ID>` | Identifier of the RDS instance, from the console or `aws rds describe-db-instances`. |
| `<DB_PARAMETER_GROUP>` | DB parameter group of the live database. A restore otherwise uses the default group. |
| `<DB_SUBNET_GROUP>` | DB subnet group of the live database. A restore otherwise uses the default group. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<RESTORED_DB_INSTANCE_ID>` | Name for the restored instance. It must not exist yet. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SECURITY_GROUP_IDS>` | VPC security group IDs of the live database. A restore otherwise uses the default group. |
| `<SNAPSHOT_ID>` | Snapshot to restore from, taken from the snapshot list. |

## Steps

1. `aws_db_instance.replica`: Confirm Terraform tracks the instance you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show aws_db_instance.replica
   ```

2. `aws_db_instance.replica`: Check that backups are on and note the latest restorable time.

   ```sh
   aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
   ```

3. `aws_db_instance.replica`: Snapshot the live instance so the restore can be undone.

   ```sh
   aws rds create-db-snapshot --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
   ```

4. `aws_db_instance.replica`: Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

   ```sh
   aws rds restore-db-instance-to-point-in-time --region eu-west-1 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
   ```

5. `aws_db_instance.replica`: To restore a snapshot instead, list them.

   ```sh
   aws rds describe-db-snapshots --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
   ```

6. `aws_db_instance.replica`: Restore the chosen snapshot to a new instance, with the same three settings.

   ```sh
   aws rds restore-db-instance-from-db-snapshot --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
   ```

7. `aws_db_instance.replica`: Wait until the new instance is available.

   ```sh
   aws rds wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
   ```

8. `aws_db_instance.replica`: Get its endpoint. Check row counts and the newest rows before anything points at it.

   ```sh
   aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
   ```

9. `aws_db_instance.replica`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

10. `aws_db_instance.replica`: Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_db_instance.replica
    ```

11. `aws_db_instance.replica`: Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_db_instance.replica <IMPORT_ID>
    ```

12. `aws_db_instance.replica`: Change the name in the code to the restored one, and any setting the restore changed.

13. `aws_db_instance.replica`: Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_db_instance.replica
    ```

14. `aws_db_instance.replica`: Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

15. `aws_db_instance.replica`: Rollback: point the application back at the old instance's endpoint. Do this first; it is the only step that restores service.

16. `aws_db_instance.replica`: Rollback: release the address from the restored instance.

    ```sh
    terraform -chdir=envs/prod state rm aws_db_instance.replica
    ```

17. `aws_db_instance.replica`: Rollback: import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_db_instance.replica <IMPORT_ID>
    ```

18. `module.database.aws_db_instance.this`: Confirm Terraform tracks the instance you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_db_instance.this
    ```

19. `module.database.aws_db_subnet_group.this`: Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_db_subnet_group.this
    ```

20. `module.database.aws_security_group.this`: Read the id of this security group; it goes in `<SECURITY_GROUP_IDS>` in the restore commands below, with the ids of any other security groups the database uses.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_security_group.this
    ```

21. `module.database.aws_db_parameter_group.this`: Read the DB parameter group the database uses: its name is the value of `<DB_PARAMETER_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_db_parameter_group.this
    ```

22. `module.database.aws_db_instance.this`: Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

23. `module.database.aws_db_instance.this`: Snapshot the live instance so the restore can be undone.

    ```sh
    aws rds create-db-snapshot --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

24. `module.database.aws_db_instance.this`: Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults.

    ```sh
    aws rds restore-db-instance-to-point-in-time --region eu-west-2 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

25. `module.database.aws_db_instance.this`: To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-snapshots --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

26. `module.database.aws_db_instance.this`: Restore the chosen snapshot to a new instance, with the same three settings.

    ```sh
    aws rds restore-db-instance-from-db-snapshot --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

27. `module.database.aws_db_instance.this`: Wait until the new instance is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

28. `module.database.aws_db_instance.this`: Get its endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
    ```

29. `module.database.aws_db_instance.this`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

30. `module.database.aws_db_instance.this`: Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm module.database.aws_db_instance.this
    ```

31. `module.database.aws_db_instance.this`: Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import module.database.aws_db_instance.this <IMPORT_ID>
    ```

32. `module.database.aws_db_instance.this`: Change the name in the code to the restored one, and any setting the restore changed.

33. `module.database.aws_db_instance.this`: Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=module.database.aws_db_instance.this
    ```

34. `module.database.aws_db_instance.this`: Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

35. `module.database.aws_db_instance.this`: Rollback: point the application back at the old instance's endpoint. Do this first; it is the only step that restores service.

36. `module.database.aws_db_instance.this`: Rollback: release the address from the restored instance.

    ```sh
    terraform -chdir=envs/prod state rm module.database.aws_db_instance.this
    ```

37. `module.database.aws_db_instance.this`: Rollback: import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import module.database.aws_db_instance.this <IMPORT_ID>
    ```
