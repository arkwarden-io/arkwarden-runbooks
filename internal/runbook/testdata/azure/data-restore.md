# Restore a data store

Restore into a new copy from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live data is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_cosmosdb_account.x`
- `azurerm_managed_disk.x`
- `azurerm_mssql_managed_instance.x`
- `azurerm_redis_cache.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: The live data store keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy. Swapping a disk or volume needs writes to it stopped.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read and write the state; read the root module's resources through its providers
- Azure: `Microsoft.Cache/redis/export/action`, `Microsoft.Cache/redis/import/action`, `Microsoft.Cache/redis/read`, `Microsoft.Compute/disks/beginGetAccess/action`, `Microsoft.Compute/disks/read`, `Microsoft.Compute/disks/write`, `Microsoft.Compute/snapshots/read`, `Microsoft.Compute/snapshots/write`, `Microsoft.Compute/virtualMachines/read`, `Microsoft.Compute/virtualMachines/write`, `Microsoft.DocumentDB/databaseAccounts/read`, `Microsoft.DocumentDB/databaseAccounts/write`, `Microsoft.DocumentDB/locations/restorableDatabaseAccounts/read`, `Microsoft.DocumentDB/locations/restorableDatabaseAccounts/restore/action`, `Microsoft.Resources/deployments/validate/action`, `Microsoft.Resources/deployments/write`, `Microsoft.Sql/managedInstances/databases/read`, `Microsoft.Sql/managedInstances/databases/write`, `Microsoft.Sql/managedInstances/read`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BLOB_CONTAINER_URL>` | URL of the blob container for the export, without a SAS token. |
| `<COSMOS_ACCOUNT_NAME>` | Name of the live Cosmos DB account. |
| `<DATABASE_NAME>` | Name of the live database. |
| `<DISK_NAME>` | Name of the live disk. |
| `<DISK_SKU>` | SKU of the old disk, such as Premium_LRS, from the first look at it. |
| `<EXPORT_BLOB_URL>` | URL of the exported .rdb blob, without a SAS token. |
| `<EXPORT_PREFIX>` | Name prefix for the exported files. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<MANAGED_INSTANCE_NAME>` | Name of the SQL managed instance. |
| `<NEW_DISK_NAME>` | Name for the restored disk. It must not exist yet. |
| `<REDIS_NAME>` | Name of the live Redis instance. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<RESOURCE_LOCATION>` | Azure location of the resource, such as uksouth. |
| `<RESTORED_COSMOS_ACCOUNT_NAME>` | Name for the restored account. It must not exist yet. |
| `<RESTORED_DATABASE_NAME>` | Name for the restored database. It must not exist yet. |
| `<RESTORED_REDIS_NAME>` | Name of the new Redis instance the data is loaded into. Never the live one: an import overwrites it. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SAFETY_SNAPSHOT_ID>` | Name for the backup you take before changing anything. It must not exist yet. |
| `<SNAPSHOT_ID>` | Snapshot to restore from, taken from the snapshot list. |
| `<VM_NAME>` | Name of the virtual machine. |
| `<ZONE>` | Zone of the resource, such as europe-west2-a. |

## Steps

1. `azurerm_cosmosdb_account.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show azurerm_cosmosdb_account.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `azurerm_cosmosdb_account.x`: *Read.* Read the backup policy. Continuous backup can be restored by these commands. Periodic backup cannot: open a support request with Microsoft instead.

   ```sh
   az cosmosdb show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <COSMOS_ACCOUNT_NAME> --query backupPolicy
   ```

   Expected: The policy type: Continuous or Periodic.

3. `azurerm_cosmosdb_account.x`: *Read.* Check the account is listed as restorable and note its earliest restore time. Continuous backup is the safety copy: the live account is not changed.

   ```sh
   az cosmosdb restorable-database-account list --subscription 00000000-0000-0000-0000-000000000001 --account-name <COSMOS_ACCOUNT_NAME>
   ```

   Expected: The account with its instance ID, creation time and oldest restorable time.

4. `azurerm_cosmosdb_account.x`: *Change.* Restore into a new account at a time just before the damage. It is open to the public network unless you add --public-network-access Disabled: add it if the live account is closed to it.

   ```sh
   az cosmosdb restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --account-name <COSMOS_ACCOUNT_NAME> --target-database-account-name <RESTORED_COSMOS_ACCOUNT_NAME> --restore-timestamp <RESTORE_TIME_UTC> --location <RESOURCE_LOCATION>
   ```

   Expected: The new account is returned. It can take a long time.

5. `azurerm_cosmosdb_account.x`: *Read.* Check it has finished. It has new keys and one region. Firewall and virtual network rules, private endpoints, role assignments, stored procedures, triggers and functions are not restored: set them again.

   ```sh
   az cosmosdb show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_COSMOS_ACCOUNT_NAME> --query "{state:provisioningState,endpoint:documentEndpoint}"
   ```

   Expected: Succeeded and the new endpoint.

6. `azurerm_cosmosdb_account.x`: Cut over: point the application at the restored copy, then watch error rates.

7. `azurerm_cosmosdb_account.x`: *Change.* Terraform: release the address from the old account. It keeps running; delete it by hand once the new one has carried traffic.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_cosmosdb_account.x
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

8. `azurerm_cosmosdb_account.x`: *Change.* Import the restored account under the same address. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_cosmosdb_account.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

9. `azurerm_cosmosdb_account.x`: Change the name in the code to the restored one, and any setting the restore changed.

10. `azurerm_cosmosdb_account.x`: *Read.* Plan: expect no changes. A diff means the code and the restored account disagree: fix the code, not the account.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_cosmosdb_account.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

11. `azurerm_cosmosdb_account.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the account, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

12. `azurerm_managed_disk.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_managed_disk.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

13. `azurerm_managed_disk.x`: *Read.* Note the SKU, size, zone and the virtual machine the disk is attached to.

    ```sh
    az disk show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <DISK_NAME> --query "{sku:sku.name,size:diskSizeGB,location:location,zones:zones,attachedTo:managedBy}"
    ```

    Expected: The SKU, size, zone and the virtual machine that uses the disk.

14. `azurerm_managed_disk.x`: *Change.* Back up the live disk with a snapshot.

    ```sh
    az snapshot create --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SAFETY_SNAPSHOT_ID> --source <DISK_NAME>
    ```

    Expected: The snapshot is returned with provisioningState Succeeded.

15. `azurerm_managed_disk.x`: *Read.* List the snapshots and pick the last good one.

    ```sh
    az snapshot list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --output table
    ```

    Expected: The snapshots of the resource group with their times.

16. `azurerm_managed_disk.x`: *Change.* Create a new disk from it, with the SKU, location and zone of the old one. Leave out --zone when the old disk has none.

    ```sh
    az disk create --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <NEW_DISK_NAME> --source <SNAPSHOT_ID> --sku <DISK_SKU> --location <RESOURCE_LOCATION> --zone <ZONE>
    ```

    Expected: The new disk is returned with provisioningState Succeeded.

17. `azurerm_managed_disk.x`: *Destroy.* Stop writes to the old disk first, then detach it. An operating system disk cannot be detached: swap it on the virtual machine instead.

    ```sh
    az vm disk detach --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <DISK_NAME>
    ```

    Expected: The command ends without an error.

18. `azurerm_managed_disk.x`: *Change.* Attach the new disk, mount it and check the files.

    ```sh
    az vm disk attach --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <NEW_DISK_NAME>
    ```

    Expected: The command ends without an error.

19. `azurerm_managed_disk.x`: Cut over: point the application at the restored copy, then watch error rates.

20. `azurerm_managed_disk.x`: *Change.* Terraform: release the address from the old disk. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_managed_disk.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

21. `azurerm_managed_disk.x`: *Change.* Import the restored disk under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_managed_disk.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

22. `azurerm_managed_disk.x`: Change the name in the code to the restored one, and any setting the restore changed.

23. `azurerm_managed_disk.x`: *Read.* Plan: expect no changes. A diff means the code and the restored disk disagree: fix the code, not the disk.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_managed_disk.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

24. `azurerm_managed_disk.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the disk, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

25. `azurerm_mssql_managed_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mssql_managed_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

26. `azurerm_mssql_managed_instance.x`: *Read.* List the databases on the instance.

    ```sh
    az sql midb list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --managed-instance <MANAGED_INSTANCE_NAME> --output table
    ```

    Expected: The databases of the instance.

27. `azurerm_mssql_managed_instance.x`: *Change.* Restore the database under a new name, at a time just before the damage. The automated backups stay as they are.

    ```sh
    az sql midb restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --managed-instance <MANAGED_INSTANCE_NAME> --name <DATABASE_NAME> --dest-name <RESTORED_DATABASE_NAME> --time <RESTORE_TIME_UTC>
    ```

    Expected: The restored database is returned without an error.

28. `azurerm_mssql_managed_instance.x`: *Read.* Wait for the status to read Online. Check row counts and the newest rows.

    ```sh
    az sql midb show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --managed-instance <MANAGED_INSTANCE_NAME> --name <RESTORED_DATABASE_NAME> --query status --output tsv
    ```

    Expected: Online is printed.

29. `azurerm_mssql_managed_instance.x`: Cut over: point the application at the restored copy, then watch error rates.

30. `azurerm_mssql_managed_instance.x`: *Read.* Terraform: expect no changes. A diff means the restore touched something the code manages.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_mssql_managed_instance.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

31. `azurerm_redis_cache.x`: *Read.* Confirm Terraform tracks the resource you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_redis_cache.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

32. `azurerm_redis_cache.x`: *Read.* Note the SKU. Export and import need the Premium tier.

    ```sh
    az redis show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REDIS_NAME> --query "{sku:sku.name,state:provisioningState,version:redisVersion}"
    ```

    Expected: The SKU, provisioning state and version.

33. `azurerm_redis_cache.x`: *Change.* Back up: export the live cache to blob storage. The cache's managed identity needs access to the container.

    ```sh
    az redis export --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REDIS_NAME> --prefix <EXPORT_PREFIX> --container <BLOB_CONTAINER_URL> --preferred-data-archive-auth-method ManagedIdentity
    ```

    Expected: The command ends without an error, and the export is in the container.

34. `azurerm_redis_cache.x`: *Destroy.* Create a new cache with the same settings as the code gives the old one. Then import the last good export into it. An import overwrites its target: never name the live cache.

    ```sh
    az redis import --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_REDIS_NAME> --files <EXPORT_BLOB_URL> --preferred-data-archive-auth-method ManagedIdentity
    ```

    Expected: The command ends without an error.

35. `azurerm_redis_cache.x`: *Read.* Check it has finished, note the host name and check the keys you expect.

    ```sh
    az redis show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_REDIS_NAME> --query "{state:provisioningState,host:hostName}"
    ```

    Expected: Succeeded and the new host name.

36. `azurerm_redis_cache.x`: Cut over: point the application at the restored copy, then watch error rates.

37. `azurerm_redis_cache.x`: *Change.* Terraform: release the address from the old cache. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_redis_cache.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

38. `azurerm_redis_cache.x`: *Change.* Import the restored cache under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_redis_cache.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

39. `azurerm_redis_cache.x`: Change the name in the code to the restored one, and any setting the restore changed.

40. `azurerm_redis_cache.x`: *Read.* Plan: expect no changes. A diff means the code and the restored cache disagree: fix the code, not the cache.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_redis_cache.x
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

41. `azurerm_redis_cache.x`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the cache, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_cosmosdb_account.x`: Point the application back at the old account. Do this first; it is the only step that restores service. What was written to the restored account since the cut-over is not in the old one: copy across what matters.

2. `azurerm_cosmosdb_account.x`: *Change.* Release the address from the restored account.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_cosmosdb_account.x
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

3. `azurerm_cosmosdb_account.x`: *Change.* Import the old account back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_cosmosdb_account.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `azurerm_managed_disk.x`: *Destroy.* Stop writes to the new disk first, then detach it. It stays, with whatever was written to it.

   ```sh
   az vm disk detach --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <NEW_DISK_NAME>
   ```

   Expected: The command ends without an error.

5. `azurerm_managed_disk.x`: *Change.* Attach the old disk again.

   ```sh
   az vm disk attach --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --vm-name <VM_NAME> --name <DISK_NAME>
   ```

   Expected: The command ends without an error.

6. `azurerm_managed_disk.x`: *Change.* Release the address from the restored disk.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_managed_disk.x
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

7. `azurerm_managed_disk.x`: *Change.* Import the old disk back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_managed_disk.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

8. `azurerm_mssql_managed_instance.x`: Point the application back at the old database. It was not changed.

9. `azurerm_redis_cache.x`: Point the application back at the old cache. Do this first; it is the only step that restores service. What was written to the restored cache since the cut-over is not in the old one: copy across what matters.

10. `azurerm_redis_cache.x`: *Change.* Release the address from the restored cache.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_redis_cache.x
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

11. `azurerm_redis_cache.x`: *Change.* Import the old cache back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_redis_cache.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".
