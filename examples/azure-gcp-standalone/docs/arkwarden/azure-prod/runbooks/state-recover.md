# Recover Terraform state

Bring back state that is locked, damaged or lost. Stop every plan and apply first. Copy the state before changing it, and finish with a plan that shows no change.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

Every resource of this environment (17): the catalogue lists them.

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None for running services. No plan or apply may run until the last step, and a wrong state version makes the next apply change or delete real resources.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Download the providers from their registry; read and write the state; read the root module's resources through its providers; remove the lock on the state
- Azure: `Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read`, `Microsoft.Storage/storageAccounts/blobServices/containers/blobs/write`, `Microsoft.Storage/storageAccounts/blobServices/containers/write`, `Microsoft.Storage/storageAccounts/blobServices/read`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<LOCK_ID>` | The ID under Lock Info in the error message. |
| `<STATE_CONTAINER>` | Blob container of the backend, from the backend block. |
| `<STATE_COPY_FILE>` | New file for the copy of the current state. State holds secrets: keep it out of the repository and delete it afterwards. |
| `<STATE_KEY>` | Path of the state object: the key in the backend block. In a workspace other than default, the s3 backend puts `env:/<workspace>/` before it (unless `workspace_key_prefix` says otherwise) and the azurerm backend adds `env:<workspace>` after it. |
| `<STATE_RESOURCE_GROUP>` | Resource group of the state storage account. |
| `<STATE_STORAGE_ACCOUNT>` | Storage account of the backend, from the backend block. |
| `<STATE_VERSION_FILE>` | New file for the older state version. State holds secrets: delete it afterwards. |
| `<STATE_VERSION_ID>` | The version to bring back, from the version list. |

## Steps

1. Root module `envs/azure-prod`. It uses the `azurerm` backend. Stop the pipelines and tell everyone who applies it to wait.

2. *Read.* Read the workspace in use. Each workspace has its own state.

   ```sh
   terraform -chdir=envs/azure-prod workspace show
   ```

   Expected: One workspace name is printed, such as default.

3. *Read.* Initialise. An error here is often the clue: access, a lock, a checksum or a missing object.

   ```sh
   terraform -chdir=envs/azure-prod init
   ```

   Expected: "Terraform has been successfully initialized" is printed.

4. *Destroy.* Locked: the error shows Lock Info with an ID and who holds it. Make sure that run has stopped. Then release the lock. This cannot be undone.

   ```sh
   terraform -chdir=envs/azure-prod force-unlock <LOCK_ID>
   ```

   Expected: Terraform asks you to type yes, then reports that the state has been unlocked.

5. *Read.* If it was only locked, stop when this plan exits 0. Exit code 2 means there are changes to read.

   ```sh
   terraform -chdir=envs/azure-prod plan -detailed-exitcode
   ```

   Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

6. *Read.* Check that blob versioning or soft delete is on for the state account.

   ```sh
   az storage account blob-service-properties show --account-name <STATE_STORAGE_ACCOUNT> --resource-group <STATE_RESOURCE_GROUP> --query "{versioning:isVersioningEnabled,softDelete:deleteRetentionPolicy}"
   ```

   Expected: Versioning is true, or soft delete is enabled with a number of days.

7. *Read.* Back up the current state blob, even a damaged one. A deleted blob cannot be downloaded by its name: go on to the list.

   ```sh
   az storage blob download --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --file <STATE_COPY_FILE> --auth-mode login
   ```

   Expected: The blob's details are printed and the file is written.

8. *Read.* List the versions, snapshots and deleted blobs. Note the current version and the last good one.

   ```sh
   az storage blob list --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --prefix <STATE_KEY> --include dsv --auth-mode login --query "[].{name:name,snapshot:snapshot,version:versionId,current:isCurrentVersion,deleted:deleted,modified:properties.lastModified}" --output table
   ```

   Expected: The blob's versions with their times; deleted ones are marked.

9. *Change.* Deleted blob, versioning off: undelete it (soft delete must be on and in retention), then take the copy above. With versioning off, an overwritten blob leaves a soft-deleted snapshot: undelete it too, then download the snapshot with --snapshot and its time in place of --version-id. With versioning on, undelete does not bring the blob back: download the last good version and upload it, as in the next two steps.

   ```sh
   az storage blob undelete --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --auth-mode login
   ```

   Expected: The command ends without an error. With versioning off, the blob is listed again.

10. *Read.* Download the last good version and read it: serial, lineage and the resources it holds.

    ```sh
    az storage blob download --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --version-id <STATE_VERSION_ID> --file <STATE_VERSION_FILE> --auth-mode login
    ```

    Expected: The blob's details are printed and the file is written.

11. *Destroy.* Restore: upload that version as the current blob. It overwrites the state.

    ```sh
    az storage blob upload --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --file <STATE_VERSION_FILE> --overwrite true --auth-mode login
    ```

    Expected: An etag is returned.

12. *Read.* Check what the state now holds. It should list `azurerm_key_vault.this` and the other resources of this root module.

    ```sh
    terraform -chdir=envs/azure-prod state list
    ```

    Expected: One address per line.

13. `azurerm_key_vault.this`: *Change.* Anything missing was created after that version. Import each one, as here for this resource. `<IMPORT_ID>` is its identifier in the cloud.

    ```sh
    terraform -chdir=envs/azure-prod import azurerm_key_vault.this <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

14. No usable version at all: import every resource of the root module this way. The catalogue says what to look for.

15. *Read.* Plan. Recovery is complete only when this exits 0: no change. Do not apply while it shows a create for something that exists.

    ```sh
    terraform -chdir=envs/azure-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

16. Delete the state files you downloaded. They hold secrets. Then start the pipelines again.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. *Destroy.* Upload the copy you took before the restore. It overwrites the current state.

   ```sh
   az storage blob upload --account-name <STATE_STORAGE_ACCOUNT> --container-name <STATE_CONTAINER> --name <STATE_KEY> --file <STATE_COPY_FILE> --overwrite true --auth-mode login
   ```

   Expected: An etag is returned.
