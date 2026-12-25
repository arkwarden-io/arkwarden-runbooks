# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_db_instance.replica`
- `module.database.aws_db_instance.this`

## Before you start

- Owner: payments-platform
- Escalation: On-call engineer (https://example.com/oncall), then Head of platform (platform-lead@example.com)
- Last tested: 2026-11-10, passed
- Expected duration: 2h
- Service impact: The live database keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy.

### Recovery targets

| Resource | RTO | RPO | Last tested |
| --- | --- | --- | --- |
| `aws_db_instance.replica` | Not recorded | Not recorded | Not recorded |
| `module.database.aws_db_instance.this` | 4h | 15m | 2026-11-10, passed |

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read and write the state; read the root module's resources through its providers
- AWS: `rds:AddTagsToResource`, `rds:CreateDBSnapshot`, `rds:DescribeDBInstances`, `rds:DescribeDBSnapshots`, `rds:RestoreDBInstanceFromDBSnapshot`, `rds:RestoreDBInstanceToPointInTime`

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

1. `aws_db_instance.replica`: *Read.* Confirm Terraform tracks the instance you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show aws_db_instance.replica
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `aws_db_instance.replica`: *Read.* Check that backups are on and note the latest restorable time.

   ```sh
   aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
   ```

   Expected: The status is available, the retention is above 0 and a latest restorable time is shown.

3. `aws_db_instance.replica`: *Change.* Snapshot the live instance so the restore can be undone.

   ```sh
   aws rds create-db-snapshot --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
   ```

   Expected: The snapshot is returned with the status creating.

4. `aws_db_instance.replica`: *Change.* Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults. It is also single-AZ: turn Multi-AZ on if the live one has it.

   ```sh
   aws rds restore-db-instance-to-point-in-time --region eu-west-1 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
   ```

   Expected: The new instance is returned with the status creating.

5. `aws_db_instance.replica`: *Read.* To restore a snapshot instead, list them.

   ```sh
   aws rds describe-db-snapshots --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
   ```

   Expected: A table of snapshots with their times. Choose one marked available from before the damage.

6. `aws_db_instance.replica`: *Change.* Restore the chosen snapshot to a new instance, with the same three settings, and check Multi-AZ.

   ```sh
   aws rds restore-db-instance-from-db-snapshot --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
   ```

   Expected: The new instance is returned with the status creating.

7. `aws_db_instance.replica`: *Read.* Wait until the new instance is available.

   ```sh
   aws rds wait db-instance-available --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
   ```

   Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

8. `aws_db_instance.replica`: *Read.* Get its endpoint. Check row counts and the newest rows before anything points at it.

   ```sh
   aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
   ```

   Expected: One host name is printed.

9. `aws_db_instance.replica`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

10. `aws_db_instance.replica`: *Change.* Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm aws_db_instance.replica
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

11. `aws_db_instance.replica`: *Change.* Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import aws_db_instance.replica <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

12. `aws_db_instance.replica`: Change the name in the code to the restored one, and any setting the restore changed.

13. `aws_db_instance.replica`: *Read.* Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_db_instance.replica
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

14. `aws_db_instance.replica`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

15. `module.database.aws_db_instance.this`: *Read.* Confirm Terraform tracks the instance you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_db_instance.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

16. `module.database.aws_db_subnet_group.this`: *Read.* Read the DB subnet group the database uses: its name is the value of `<DB_SUBNET_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_db_subnet_group.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

17. `module.database.aws_security_group.this`: *Read.* Read the id of this security group; it goes in `<SECURITY_GROUP_IDS>` in the restore commands below, with the ids of any other security groups the database uses.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_security_group.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

18. `module.database.aws_db_parameter_group.this`: *Read.* Read the DB parameter group the database uses: its name is the value of `<DB_PARAMETER_GROUP>` in the restore commands below.

    ```sh
    terraform -chdir=envs/prod state show module.database.aws_db_parameter_group.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

19. `module.database.aws_db_instance.this`: *Read.* Check that backups are on and note the latest restorable time.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,BackupRetentionPeriod,LatestRestorableTime]" --output text
    ```

    Expected: The status is available, the retention is above 0 and a latest restorable time is shown.

20. `module.database.aws_db_instance.this`: *Change.* Snapshot the live instance so the restore can be undone.

    ```sh
    aws rds create-db-snapshot --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <BEFORE_RESTORE_SNAPSHOT_ID>
    ```

    Expected: The snapshot is returned with the status creating.

21. `module.database.aws_db_instance.this`: *Change.* Restore to a new instance at a time just before the damage. Set the subnet group, security groups and parameter group yourself: a restore otherwise gets the defaults. It is also single-AZ: turn Multi-AZ on if the live one has it.

    ```sh
    aws rds restore-db-instance-to-point-in-time --region eu-west-2 --source-db-instance-identifier <DB_INSTANCE_ID> --target-db-instance-identifier <RESTORED_DB_INSTANCE_ID> --restore-time <RESTORE_TIME_UTC> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

    Expected: The new instance is returned with the status creating.

22. `module.database.aws_db_instance.this`: *Read.* To restore a snapshot instead, list them.

    ```sh
    aws rds describe-db-snapshots --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBSnapshots[].[DBSnapshotIdentifier,SnapshotCreateTime,Status]" --output table
    ```

    Expected: A table of snapshots with their times. Choose one marked available from before the damage.

23. `module.database.aws_db_instance.this`: *Change.* Restore the chosen snapshot to a new instance, with the same three settings, and check Multi-AZ.

    ```sh
    aws rds restore-db-instance-from-db-snapshot --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --db-snapshot-identifier <SNAPSHOT_ID> --db-subnet-group-name <DB_SUBNET_GROUP> --vpc-security-group-ids <SECURITY_GROUP_IDS> --db-parameter-group-name <DB_PARAMETER_GROUP>
    ```

    Expected: The new instance is returned with the status creating.

24. `module.database.aws_db_instance.this`: *Read.* Wait until the new instance is available.

    ```sh
    aws rds wait db-instance-available --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID>
    ```

    Expected: The command returns with no output once the instance is available. If it gives up first (exit code 255), run it again.

25. `module.database.aws_db_instance.this`: *Read.* Get its endpoint. Check row counts and the newest rows before anything points at it.

    ```sh
    aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <RESTORED_DB_INSTANCE_ID> --query "DBInstances[0].Endpoint.Address" --output text
    ```

    Expected: One host name is printed.

26. `module.database.aws_db_instance.this`: Cut over: repoint the application or the DNS record at the new endpoint, then watch error rates.

27. `module.database.aws_db_instance.this`: *Change.* Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm module.database.aws_db_instance.this
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

28. `module.database.aws_db_instance.this`: *Change.* Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import module.database.aws_db_instance.this <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

29. `module.database.aws_db_instance.this`: Change the name in the code to the restored one, and any setting the restore changed.

30. `module.database.aws_db_instance.this`: *Read.* Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/prod plan -target=module.database.aws_db_instance.this
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

31. `module.database.aws_db_instance.this`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_db_instance.replica`: Point the application back at the old instance. Do this first; it is the only step that restores service. What was written to the restored instance since the cut-over is not in the old one: copy across what matters.

2. `aws_db_instance.replica`: *Change.* Release the address from the restored instance.

   ```sh
   terraform -chdir=envs/prod state rm aws_db_instance.replica
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

3. `aws_db_instance.replica`: *Change.* Import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import aws_db_instance.replica <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `module.database.aws_db_instance.this`: Point the application back at the old instance. Do this first; it is the only step that restores service. What was written to the restored instance since the cut-over is not in the old one: copy across what matters.

5. `module.database.aws_db_instance.this`: *Change.* Release the address from the restored instance.

   ```sh
   terraform -chdir=envs/prod state rm module.database.aws_db_instance.this
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

6. `module.database.aws_db_instance.this`: *Change.* Import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import module.database.aws_db_instance.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".
