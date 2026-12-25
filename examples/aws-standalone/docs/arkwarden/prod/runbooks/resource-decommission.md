# Decommission a resource

Find what refers to it, back it up, then either take it out of Terraform and keep it, or destroy it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.database.aws_db_instance.this`
- `module.service.aws_ecs_service.this`
- `module.storage.aws_s3_bucket.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Keeping the resource changes nothing for the service. Destroying it breaks whatever still uses it, and cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- AWS: `ecs:DescribeServices`, `rds:AddTagsToResource`, `rds:CreateDBSnapshot`, `rds:DescribeDBSnapshots`, `s3:GetObject`, `s3:ListBucket`
- This machine: Read the repository

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BACKUP_DIR>` | Local directory for the copy, with enough free space. Keep it private. |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<CONFIG_BACKUP_FILE>` | File for the saved settings. It can hold environment variables: keep it private and out of the repository. |
| `<DB_INSTANCE_ID>` | Identifier of the RDS instance, from the console or `aws rds describe-db-instances`. |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<FINAL_SNAPSHOT_ID>` | Name for the last snapshot before removal. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<SEARCH_NAME>` | The resource's name in the cloud, as applications would write it. |

## Steps

1. `module.database.aws_db_instance.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

   ```sh
   terraform -chdir=envs/prod state show module.database.aws_db_instance.this
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `module.database.aws_db_instance.this`: The code shows these referring to it: `module.database.aws_cloudwatch_metric_alarm.cpu`. Change or remove each one first, in the same change or an earlier one.

3. `module.database.aws_db_instance.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

   ```sh
   git grep -n <SEARCH_NAME>
   ```

   Expected: Each line that names it, with the file and line number. No output means no match in this repository.

4. `module.database.aws_db_instance.this`: *Change.* Back up: take a last snapshot. A manual snapshot outlives the instance.

   ```sh
   aws rds create-db-snapshot --region <REGION> --db-instance-identifier <DB_INSTANCE_ID> --db-snapshot-identifier <FINAL_SNAPSHOT_ID>
   ```

   Expected: The snapshot is returned with the status creating.

5. `module.database.aws_db_instance.this`: *Read.* Wait until it is available.

   ```sh
   aws rds wait db-snapshot-available --region <REGION> --db-snapshot-identifier <FINAL_SNAPSHOT_ID>
   ```

   Expected: The command returns with no output once the snapshot is available. If it gives up first (exit code 255), run it again.

6. `module.database.aws_db_instance.this`: An RDS or Aurora destroy fails unless the state holds `skip_final_snapshot = true` or a `final_snapshot_identifier`: to destroy it, apply that change on its own first.

7. `module.database.aws_db_instance.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

8. `module.database.aws_db_instance.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

9. `module.database.aws_db_instance.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

10. `module.database.aws_db_instance.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

11. `module.database.aws_db_instance.this`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

12. `module.database.aws_db_instance.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

13. `module.service.aws_ecs_service.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show module.service.aws_ecs_service.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

14. `module.service.aws_ecs_service.this`: The code shows these referring to it: `module.service.aws_appautoscaling_target.this`. Change or remove each one first, in the same change or an earlier one.

15. `module.service.aws_ecs_service.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

16. `module.service.aws_ecs_service.this`: *Read.* Back up: save the service's settings.

    ```sh
    aws ecs describe-services --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> > <CONFIG_BACKUP_FILE>
    ```

    Expected: The command returns with no output.

17. `module.service.aws_ecs_service.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

18. `module.service.aws_ecs_service.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

19. `module.service.aws_ecs_service.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

20. `module.service.aws_ecs_service.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

21. `module.service.aws_ecs_service.this`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

22. `module.service.aws_ecs_service.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

23. `module.storage.aws_s3_bucket.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show module.storage.aws_s3_bucket.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

24. `module.storage.aws_s3_bucket.this`: The code shows these referring to it: `module.storage.aws_s3_bucket_lifecycle_configuration.this`, `module.storage.aws_s3_bucket_ownership_controls.this`, `module.storage.aws_s3_bucket_public_access_block.this`, `module.storage.aws_s3_bucket_server_side_encryption_configuration.this`, `module.storage.aws_s3_bucket_versioning.this`. Change or remove each one first, in the same change or an earlier one.

25. `module.storage.aws_s3_bucket.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

26. `module.storage.aws_s3_bucket.this`: *Read.* Back up: copy the current objects. Older versions are not copied by this.

    ```sh
    aws s3 sync s3://<BUCKET_NAME> <BACKUP_DIR> --region <REGION>
    ```

    Expected: One line per downloaded object, and no error.

27. `module.storage.aws_s3_bucket.this`: A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.

28. `module.storage.aws_s3_bucket.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

29. `module.storage.aws_s3_bucket.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

30. `module.storage.aws_s3_bucket.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

31. `module.storage.aws_s3_bucket.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

32. `module.storage.aws_s3_bucket.this`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

33. `module.storage.aws_s3_bucket.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.database.aws_db_instance.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import module.database.aws_db_instance.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

2. `module.database.aws_db_instance.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

3. `module.service.aws_ecs_service.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import module.service.aws_ecs_service.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `module.service.aws_ecs_service.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

5. `module.storage.aws_s3_bucket.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import module.storage.aws_s3_bucket.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

6. `module.storage.aws_s3_bucket.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.
