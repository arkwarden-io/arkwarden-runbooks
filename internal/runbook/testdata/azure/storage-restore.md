# Restore objects in storage

Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_storage_account.data`
- `azurerm_storage_account.data_dr`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None for the application's other data. The restored objects change under anything that reads them.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Azure: `Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read`, `Microsoft.Storage/storageAccounts/blobServices/containers/blobs/write`, `Microsoft.Storage/storageAccounts/blobServices/containers/write`, `Microsoft.Storage/storageAccounts/blobServices/read`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BLOB_NAME>` | Name of the blob to restore. |
| `<BLOB_NAME_PREFIX>` | Name prefix of the blobs to look for. |
| `<BLOB_VERSION_URI>` | URI of the blob version or snapshot to bring back, with its versionid or snapshot query, from the blob list. |
| `<CONTAINER_NAME>` | Blob container name. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<STORAGE_ACCOUNT_NAME>` | Name of the storage account. |

## Steps

1. `azurerm_storage_account.data`: *Read.* Check that blob versioning, soft delete or point-in-time restore is on. Without any of them deleted blobs cannot be recovered.

   ```sh
   az storage account blob-service-properties show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --account-name <STORAGE_ACCOUNT_NAME> --query "{versioning:isVersioningEnabled,softDelete:deleteRetentionPolicy,pointInTime:restorePolicy}"
   ```

   Expected: At least one of versioning, soft delete or point-in-time restore is on.

2. `azurerm_storage_account.data`: *Read.* List the blobs with deleted items, snapshots and versions included.

   ```sh
   az storage blob list --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --prefix <BLOB_NAME_PREFIX> --include dsv --auth-mode login --output table
   ```

   Expected: The blobs, their versions and the deleted ones are listed.

3. `azurerm_storage_account.data`: *Change.* Deleted blob, or one overwritten with versioning off: undelete it (soft delete must be on and in retention). With versioning off, an overwrite leaves a soft-deleted snapshot, which this brings back. With versioning on, it brings back only deleted versions, not the blob itself: go on to the copy.

   ```sh
   az storage blob undelete --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login
   ```

   Expected: The command ends without an error. With versioning off, the blob is listed again.

4. `azurerm_storage_account.data`: *Destroy.* Overwritten blob, or a deleted one with versioning on: copy the good version, or with versioning off the good snapshot, to the blob's own name.

   ```sh
   az storage blob copy start --account-name <STORAGE_ACCOUNT_NAME> --destination-container <CONTAINER_NAME> --destination-blob <BLOB_NAME> --source-uri <BLOB_VERSION_URI> --auth-mode login
   ```

   Expected: The copy is accepted with the status success or pending.

5. `azurerm_storage_account.data`: *Read.* Check the blob: size and last modified.

   ```sh
   az storage blob show --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login --query "{size:properties.contentLength,modified:properties.lastModified}"
   ```

   Expected: The size and time of the version you brought back.

6. `azurerm_storage_account.data`: *Read.* Terraform: expect no changes. A diff on the blob properties means the code and the account disagree, and the next recovery may not work.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_storage_account.data
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

7. `azurerm_storage_account.data_dr`: *Read.* Check that blob versioning, soft delete or point-in-time restore is on. Without any of them deleted blobs cannot be recovered.

   ```sh
   az storage account blob-service-properties show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --account-name <STORAGE_ACCOUNT_NAME> --query "{versioning:isVersioningEnabled,softDelete:deleteRetentionPolicy,pointInTime:restorePolicy}"
   ```

   Expected: At least one of versioning, soft delete or point-in-time restore is on.

8. `azurerm_storage_account.data_dr`: *Read.* List the blobs with deleted items, snapshots and versions included.

   ```sh
   az storage blob list --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --prefix <BLOB_NAME_PREFIX> --include dsv --auth-mode login --output table
   ```

   Expected: The blobs, their versions and the deleted ones are listed.

9. `azurerm_storage_account.data_dr`: *Change.* Deleted blob, or one overwritten with versioning off: undelete it (soft delete must be on and in retention). With versioning off, an overwrite leaves a soft-deleted snapshot, which this brings back. With versioning on, it brings back only deleted versions, not the blob itself: go on to the copy.

   ```sh
   az storage blob undelete --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login
   ```

   Expected: The command ends without an error. With versioning off, the blob is listed again.

10. `azurerm_storage_account.data_dr`: *Destroy.* Overwritten blob, or a deleted one with versioning on: copy the good version, or with versioning off the good snapshot, to the blob's own name.

    ```sh
    az storage blob copy start --account-name <STORAGE_ACCOUNT_NAME> --destination-container <CONTAINER_NAME> --destination-blob <BLOB_NAME> --source-uri <BLOB_VERSION_URI> --auth-mode login
    ```

    Expected: The copy is accepted with the status success or pending.

11. `azurerm_storage_account.data_dr`: *Read.* Check the blob: size and last modified.

    ```sh
    az storage blob show --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login --query "{size:properties.contentLength,modified:properties.lastModified}"
    ```

    Expected: The size and time of the version you brought back.

12. `azurerm_storage_account.data_dr`: *Read.* Terraform: expect no changes. A diff on the blob properties means the code and the account disagree, and the next recovery may not work.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_storage_account.data_dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_storage_account.data`: A restore only adds a version or undeletes a blob. To undo it, copy the previous version back the same way.

2. `azurerm_storage_account.data_dr`: A restore only adds a version or undeletes a blob. To undo it, copy the previous version back the same way.
