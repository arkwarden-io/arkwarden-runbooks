# Decommission a resource

Find what refers to it, back it up, then either take it out of Terraform and keep it, or destroy it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.api.google_cloud_run_v2_service.this`
- `module.exports.google_storage_bucket.this`
- `module.sql.google_sql_database_instance.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Keeping the resource changes nothing for the service. Destroying it breaks whatever still uses it, and cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- Google Cloud: `cloudsql.instances.export`, `cloudsql.instances.get`, `run.services.get`, `storage.objects.get`, `storage.objects.list`
- This machine: Read the repository

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BACKUP_BUCKET_NAME>` | Bucket for the export. It must not be one that is being removed. |
| `<BACKUP_DIR>` | Local directory for the copy, with enough free space. Keep it private. |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<CONFIG_BACKUP_FILE>` | File for the saved settings. It can hold environment variables: keep it private and out of the repository. |
| `<DATABASE_NAME>` | Name of the live database. |
| `<DUMP_FILE>` | Name of the dump file. It must not exist yet. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<INSTANCE_NAME>` | Cloud SQL instance ID of the live instance. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<SEARCH_NAME>` | The resource's name in the cloud, as applications would write it. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |

## Steps

1. `module.api.google_cloud_run_v2_service.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

   ```sh
   terraform -chdir=envs/gcp-prod state show module.api.google_cloud_run_v2_service.this
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `module.api.google_cloud_run_v2_service.this`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

3. `module.api.google_cloud_run_v2_service.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

   ```sh
   git grep -n <SEARCH_NAME>
   ```

   Expected: Each line that names it, with the file and line number. No output means no match in this repository.

4. `module.api.google_cloud_run_v2_service.this`: *Read.* Back up: save the service's definition.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --format=export > <CONFIG_BACKUP_FILE>
   ```

   Expected: The command ends without an error and the file is not empty.

5. `module.api.google_cloud_run_v2_service.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

6. `module.api.google_cloud_run_v2_service.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

7. `module.api.google_cloud_run_v2_service.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

   ```sh
   terraform -chdir=envs/gcp-prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

8. `module.api.google_cloud_run_v2_service.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

   ```sh
   terraform -chdir=envs/gcp-prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

9. `module.api.google_cloud_run_v2_service.this`: *Read.* Check the address is no longer listed.

   ```sh
   terraform -chdir=envs/gcp-prod state list
   ```

   Expected: One address per line.

10. `module.api.google_cloud_run_v2_service.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/gcp-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

11. `module.exports.google_storage_bucket.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/gcp-prod state show module.exports.google_storage_bucket.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

12. `module.exports.google_storage_bucket.this`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

13. `module.exports.google_storage_bucket.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

14. `module.exports.google_storage_bucket.this`: *Read.* Back up: copy the current objects. Older generations are not copied by this.

    ```sh
    gcloud storage cp --recursive gs://<BUCKET_NAME> <BACKUP_DIR> --project <PROJECT_ID>
    ```

    Expected: The copy completes without an error.

15. `module.exports.google_storage_bucket.this`: A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.

16. `module.exports.google_storage_bucket.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

17. `module.exports.google_storage_bucket.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

18. `module.exports.google_storage_bucket.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/gcp-prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

19. `module.exports.google_storage_bucket.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/gcp-prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

20. `module.exports.google_storage_bucket.this`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/gcp-prod state list
    ```

    Expected: One address per line.

21. `module.exports.google_storage_bucket.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/gcp-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

22. `module.sql.google_sql_database_instance.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/gcp-prod state show module.sql.google_sql_database_instance.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

23. `module.sql.google_sql_database_instance.this`: The code shows these referring to it: `module.sql.google_sql_database.orders`. Change or remove each one first, in the same change or an earlier one.

24. `module.sql.google_sql_database_instance.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

25. `module.sql.google_sql_database_instance.this`: *Change.* Back up: export each database to a bucket that stays. The instance's service account needs write access to it.

    ```sh
    gcloud sql export sql <INSTANCE_NAME> gs://<BACKUP_BUCKET_NAME>/<DUMP_FILE> --database <DATABASE_NAME> --project <PROJECT_ID>
    ```

    Expected: The export finishes without an error.

26. `module.sql.google_sql_database_instance.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

27. `module.sql.google_sql_database_instance.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

28. `module.sql.google_sql_database_instance.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/gcp-prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

29. `module.sql.google_sql_database_instance.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/gcp-prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

30. `module.sql.google_sql_database_instance.this`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/gcp-prod state list
    ```

    Expected: One address per line.

31. `module.sql.google_sql_database_instance.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/gcp-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.api.google_cloud_run_v2_service.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/gcp-prod import module.api.google_cloud_run_v2_service.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

2. `module.api.google_cloud_run_v2_service.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

3. `module.exports.google_storage_bucket.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/gcp-prod import module.exports.google_storage_bucket.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `module.exports.google_storage_bucket.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

5. `module.sql.google_sql_database_instance.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/gcp-prod import module.sql.google_sql_database_instance.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

6. `module.sql.google_sql_database_instance.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.
