# Restore objects in storage

Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `azurerm_storage_account.data`
- `azurerm_storage_account.data_dr`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BLOB_NAME>` | Name of the blob to restore. |
| `<BLOB_NAME_PREFIX>` | Name prefix of the blobs to look for. |
| `<BLOB_VERSION_URI>` | URI of the blob version to bring back, with its versionid query, from the version list. |
| `<CONTAINER_NAME>` | Blob container name. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<STORAGE_ACCOUNT_NAME>` | Name of the storage account. |

## Steps

1. `azurerm_storage_account.data`: Check that blob versioning, soft delete or point-in-time restore is on. Without any of them deleted blobs cannot be recovered.

   ```sh
   az storage account blob-service-properties show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --account-name <STORAGE_ACCOUNT_NAME> --query "{versioning:isVersioningEnabled,softDelete:deleteRetentionPolicy,pointInTime:restorePolicy}"
   ```

2. `azurerm_storage_account.data`: List the blobs with deleted items and versions included.

   ```sh
   az storage blob list --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --prefix <BLOB_NAME_PREFIX> --include dv --auth-mode login --output table
   ```

3. `azurerm_storage_account.data`: Deleted blob: undelete it (soft delete must be on and in retention).

   ```sh
   az storage blob undelete --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login
   ```

4. `azurerm_storage_account.data`: Overwritten blob: copy the good version over the current blob.

   ```sh
   az storage blob copy start --account-name <STORAGE_ACCOUNT_NAME> --destination-container <CONTAINER_NAME> --destination-blob <BLOB_NAME> --source-uri <BLOB_VERSION_URI> --auth-mode login
   ```

5. `azurerm_storage_account.data`: Check the blob: size and last modified.

   ```sh
   az storage blob show --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login --query "{size:properties.contentLength,modified:properties.lastModified}"
   ```

6. `azurerm_storage_account.data`: Terraform: expect no changes. A diff on the blob properties means the code and the account disagree, and the next recovery may not work.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_storage_account.data
   ```

7. `azurerm_storage_account.data`: Rollback: a restore only adds a version or undeletes a blob. To undo it, copy the previous version back the same way.

8. `azurerm_storage_account.data_dr`: Check that blob versioning, soft delete or point-in-time restore is on. Without any of them deleted blobs cannot be recovered.

   ```sh
   az storage account blob-service-properties show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --account-name <STORAGE_ACCOUNT_NAME> --query "{versioning:isVersioningEnabled,softDelete:deleteRetentionPolicy,pointInTime:restorePolicy}"
   ```

9. `azurerm_storage_account.data_dr`: List the blobs with deleted items and versions included.

   ```sh
   az storage blob list --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --prefix <BLOB_NAME_PREFIX> --include dv --auth-mode login --output table
   ```

10. `azurerm_storage_account.data_dr`: Deleted blob: undelete it (soft delete must be on and in retention).

    ```sh
    az storage blob undelete --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login
    ```

11. `azurerm_storage_account.data_dr`: Overwritten blob: copy the good version over the current blob.

    ```sh
    az storage blob copy start --account-name <STORAGE_ACCOUNT_NAME> --destination-container <CONTAINER_NAME> --destination-blob <BLOB_NAME> --source-uri <BLOB_VERSION_URI> --auth-mode login
    ```

12. `azurerm_storage_account.data_dr`: Check the blob: size and last modified.

    ```sh
    az storage blob show --account-name <STORAGE_ACCOUNT_NAME> --container-name <CONTAINER_NAME> --name <BLOB_NAME> --auth-mode login --query "{size:properties.contentLength,modified:properties.lastModified}"
    ```

13. `azurerm_storage_account.data_dr`: Terraform: expect no changes. A diff on the blob properties means the code and the account disagree, and the next recovery may not work.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_storage_account.data_dr
    ```

14. `azurerm_storage_account.data_dr`: Rollback: a restore only adds a version or undeletes a blob. To undo it, copy the previous version back the same way.
