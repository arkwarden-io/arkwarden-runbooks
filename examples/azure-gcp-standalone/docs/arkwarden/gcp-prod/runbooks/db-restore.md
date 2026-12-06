# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.sql.google_sql_database_instance.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BACKUP_ID>` | Backup run ID from `gcloud sql backups list`. |
| `<CLONE_INSTANCE_NAME>` | Cloud SQL instance ID for the clone. It must not exist yet. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<INSTANCE_NAME>` | Cloud SQL instance ID of the live instance. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SCRATCH_INSTANCE_NAME>` | Cloud SQL instance you create for the restore, with the same database version and at least as much storage as the live one. The backup overwrites it. Never the live instance. |

## Steps

1. `module.sql.google_sql_database_instance.this`: Confirm Terraform tracks the instance you are about to restore.

   ```sh
   terraform -chdir=envs/gcp-prod state show module.sql.google_sql_database_instance.this
   ```

2. `module.sql.google_sql_database_instance.this`: Check that backups and point-in-time recovery are on.

   ```sh
   gcloud sql instances describe <INSTANCE_NAME> --project <PROJECT_ID> --format="yaml(state,settings.backupConfiguration)"
   ```

3. `module.sql.google_sql_database_instance.this`: Clone the instance as it was just before the damage. The clone is a new instance; the live one is untouched. Needs point-in-time recovery.

   ```sh
   gcloud sql instances clone <INSTANCE_NAME> <CLONE_INSTANCE_NAME> --point-in-time <RESTORE_TIME_UTC> --project <PROJECT_ID>
   ```

4. `module.sql.google_sql_database_instance.this`: Check the clone is RUNNABLE and note its connection name. Compare its users and flags with the source, and check the data.

   ```sh
   gcloud sql instances describe <CLONE_INSTANCE_NAME> --project <PROJECT_ID> --format="value(state,connectionName)"
   ```

5. `module.sql.google_sql_database_instance.this`: Without point-in-time recovery, list the backups.

   ```sh
   gcloud sql backups list --instance <INSTANCE_NAME> --project <PROJECT_ID>
   ```

6. `module.sql.google_sql_database_instance.this`: A backup restores into an instance that already exists, so create a scratch instance first: a new one with the same database version and at least as much storage as the source.

7. `module.sql.google_sql_database_instance.this`: Restore the chosen backup into the scratch instance. This overwrites the target: never name the live instance.

   ```sh
   gcloud sql backups restore <BACKUP_ID> --restore-instance <SCRATCH_INSTANCE_NAME> --backup-instance <INSTANCE_NAME> --project <PROJECT_ID>
   ```

8. `module.sql.google_sql_database_instance.this`: Check the scratch instance is RUNNABLE and note its connection name. Compare its users and flags with the source, and check the data.

   ```sh
   gcloud sql instances describe <SCRATCH_INSTANCE_NAME> --project <PROJECT_ID> --format="value(state,connectionName)"
   ```

9. `module.sql.google_sql_database_instance.this`: Cut over: point the application at the connection name of the clone, or of the scratch instance after a backup restore, then watch error rates.

10. `module.sql.google_sql_database_instance.this`: Terraform: release the address from the old instance. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/gcp-prod state rm module.sql.google_sql_database_instance.this
    ```

11. `module.sql.google_sql_database_instance.this`: Import the restored instance under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/gcp-prod import module.sql.google_sql_database_instance.this <IMPORT_ID>
    ```

12. `module.sql.google_sql_database_instance.this`: Change the name in the code to the restored one, and any setting the restore changed.

13. `module.sql.google_sql_database_instance.this`: Plan: expect no changes. A diff means the code and the restored instance disagree: fix the code, not the instance.

    ```sh
    terraform -chdir=envs/gcp-prod plan -target=module.sql.google_sql_database_instance.this
    ```

14. `module.sql.google_sql_database_instance.this`: Terraform: plan the whole root module. The targeted plan above hides what depends on the instance, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/gcp-prod plan -detailed-exitcode
    ```

15. `module.sql.google_sql_database_instance.this`: Rollback: point the application back at the old instance's endpoint. Do this first; it is the only step that restores service.

16. `module.sql.google_sql_database_instance.this`: Rollback: release the address from the restored instance.

    ```sh
    terraform -chdir=envs/gcp-prod state rm module.sql.google_sql_database_instance.this
    ```

17. `module.sql.google_sql_database_instance.this`: Rollback: import the old instance back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/gcp-prod import module.sql.google_sql_database_instance.this <IMPORT_ID>
    ```
