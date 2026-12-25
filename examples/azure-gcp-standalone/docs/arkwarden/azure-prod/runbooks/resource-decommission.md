# Decommission a resource

Find what refers to it, back it up, then either take it out of Terraform and keep it, or destroy it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.postgres.azurerm_postgresql_flexible_server.this`
- `module.storage.azurerm_storage_account.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Keeping the resource changes nothing for the service. Destroying it breaks whatever still uses it, and cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- Azure: `Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read`
- Database: Connect to the database and SELECT on every table and sequence in it
- This machine: Read the repository

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BACKUP_DIR>` | Local directory for the copy, with enough free space. Keep it private. |
| `<CONTAINER_NAME>` | Blob container name. |
| `<DATABASE_NAME>` | Name of the live database. |
| `<DB_HOST>` | Host name of the database server. |
| `<DB_USER>` | Database user that may read every table. The tool asks for the password; never put it on the command line. |
| `<DUMP_FILE>` | Name of the dump file. It must not exist yet. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<SEARCH_NAME>` | The resource's name in the cloud, as applications would write it. |
| `<STORAGE_ACCOUNT_NAME>` | Name of the storage account. |

## Steps

1. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

   ```sh
   terraform -chdir=envs/azure-prod state show module.postgres.azurerm_postgresql_flexible_server.this
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `module.postgres.azurerm_postgresql_flexible_server.this`: The code shows these referring to it: `module.postgres.azurerm_postgresql_flexible_server_configuration.log_min_duration`, `module.postgres.azurerm_postgresql_flexible_server_database.orders`. Change or remove each one first, in the same change or an earlier one.

3. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

   ```sh
   git grep -n <SEARCH_NAME>
   ```

   Expected: Each line that names it, with the file and line number. No output means no match in this repository.

4. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Back up: dump each database to a file, from a machine that can reach the server. The server's own backups do not outlive it for long.

   ```sh
   pg_dump --host <DB_HOST> --username <DB_USER> --format custom --file <DUMP_FILE> <DATABASE_NAME>
   ```

   Expected: The command ends with no output and the file is not empty.

5. `module.postgres.azurerm_postgresql_flexible_server.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

6. `module.postgres.azurerm_postgresql_flexible_server.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

7. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

   ```sh
   terraform -chdir=envs/azure-prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

8. `module.postgres.azurerm_postgresql_flexible_server.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

   ```sh
   terraform -chdir=envs/azure-prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

9. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Check the address is no longer listed.

   ```sh
   terraform -chdir=envs/azure-prod state list
   ```

   Expected: One address per line.

10. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/azure-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

11. `module.storage.azurerm_storage_account.this`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/azure-prod state show module.storage.azurerm_storage_account.this
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

12. `module.storage.azurerm_storage_account.this`: The code shows these referring to it: `module.storage.azurerm_storage_container.exports`. Change or remove each one first, in the same change or an earlier one.

13. `module.storage.azurerm_storage_account.this`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

14. `module.storage.azurerm_storage_account.this`: *Read.* Back up: download the blobs, container by container. Queues, tables and file shares need their own copy.

    ```sh
    az storage blob download-batch --account-name <STORAGE_ACCOUNT_NAME> --source <CONTAINER_NAME> --destination <BACKUP_DIR> --auth-mode login
    ```

    Expected: The downloaded blobs are listed, with no error.

15. `module.storage.azurerm_storage_account.this`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

16. `module.storage.azurerm_storage_account.this`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

17. `module.storage.azurerm_storage_account.this`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/azure-prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

18. `module.storage.azurerm_storage_account.this`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/azure-prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

19. `module.storage.azurerm_storage_account.this`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/azure-prod state list
    ```

    Expected: One address per line.

20. `module.storage.azurerm_storage_account.this`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/azure-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.postgres.azurerm_postgresql_flexible_server.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/azure-prod import module.postgres.azurerm_postgresql_flexible_server.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

2. `module.postgres.azurerm_postgresql_flexible_server.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

3. `module.storage.azurerm_storage_account.this`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/azure-prod import module.storage.azurerm_storage_account.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `module.storage.azurerm_storage_account.this`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.
