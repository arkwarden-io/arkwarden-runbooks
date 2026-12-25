# Decommission a resource

Find what refers to it, back it up, then either take it out of Terraform and keep it, or destroy it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_container_app.x`
- `azurerm_cosmosdb_account.x`
- `azurerm_linux_function_app.x`
- `azurerm_linux_virtual_machine.x`
- `azurerm_linux_web_app.x`
- `azurerm_managed_disk.x`
- `azurerm_mssql_database.app`
- `azurerm_mssql_database.dr`
- `azurerm_mssql_managed_instance.x`
- `azurerm_mysql_flexible_server.cms`
- `azurerm_mysql_flexible_server.dr`
- `azurerm_postgresql_flexible_server.dr`
- `azurerm_postgresql_flexible_server.orders`
- `azurerm_redis_cache.x`
- `azurerm_storage_account.data`
- `azurerm_storage_account.data_dr`
- `azurerm_windows_function_app.x`
- `azurerm_windows_virtual_machine.x`
- `azurerm_windows_web_app.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Keeping the resource changes nothing for the service. Destroying it breaks whatever still uses it, and cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- Azure: `Microsoft.App/containerApps/read`, `Microsoft.Cache/redis/export/action`, `Microsoft.Compute/disks/beginGetAccess/action`, `Microsoft.Compute/disks/read`, `Microsoft.Compute/snapshots/read`, `Microsoft.Compute/snapshots/write`, `Microsoft.Compute/virtualMachines/read`, `Microsoft.DocumentDB/databaseAccounts/read`, `Microsoft.DocumentDB/locations/restorableDatabaseAccounts/read`, `Microsoft.Sql/managedInstances/databases/read`, `Microsoft.Sql/servers/databases/read`, `Microsoft.Sql/servers/databases/write`, `Microsoft.Sql/servers/read`, `Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read`, `Microsoft.Web/sites/config/list/action`, `Microsoft.Web/sites/config/read`, `Microsoft.Web/sites/publishxml/action`, `Microsoft.Web/sites/read`
- Database: SELECT on the database, plus SHOW VIEW, TRIGGER and PROCESS; connect to the database and SELECT on every table and sequence in it
- This machine: Read the repository

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BACKUP_DATABASE_NAME>` | Name for the copy of the database. |
| `<BACKUP_DIR>` | Local directory for the copy, with enough free space. Keep it private. |
| `<BACKUP_SERVER_NAME>` | SQL server that keeps the copy. It must not be one that is being removed. |
| `<BLOB_CONTAINER_URL>` | URL of the blob container for the export, without a SAS token. |
| `<CONFIG_BACKUP_FILE>` | File for the saved settings. It can hold environment variables: keep it private and out of the repository. |
| `<CONNECTIONS_BACKUP_FILE>` | New file for the connection strings. It holds secrets: keep it private and out of the repository. |
| `<CONTAINER_APP_NAME>` | Name of the container app. |
| `<CONTAINER_NAME>` | Blob container name. |
| `<COSMOS_ACCOUNT_NAME>` | Name of the live Cosmos DB account. |
| `<DATABASE_NAME>` | Name of the live database. |
| `<DB_HOST>` | Host name of the database server. |
| `<DB_USER>` | Database user that may read every table. The tool asks for the password; never put it on the command line. |
| `<DISK_NAME>` | Name of the live disk. |
| `<DUMP_FILE>` | Name of the dump file. It must not exist yet. |
| `<EXPORT_PREFIX>` | Name prefix for the exported files. |
| `<FUNCTION_APP_NAME>` | Name of the function app. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<MANAGED_INSTANCE_NAME>` | Name of the SQL managed instance. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<REDIS_NAME>` | Name of the live Redis instance. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<SAFETY_SNAPSHOT_ID>` | Name for the backup you take before changing anything. It must not exist yet. |
| `<SEARCH_NAME>` | The resource's name in the cloud, as applications would write it. |
| `<SETTINGS_BACKUP_FILE>` | New file for the app settings. It can hold secrets: keep it private and out of the repository. |
| `<SQL_SERVER_NAME>` | Name of the Azure SQL logical server. |
| `<STORAGE_ACCOUNT_NAME>` | Name of the storage account. |
| `<VM_NAME>` | Name of the virtual machine. |
| `<WEBAPP_NAME>` | Name of the App Service app the certificate is bound to. |

## Steps

1. `azurerm_container_app.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

   ```sh
   terraform -chdir=envs/prod state show azurerm_container_app.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `azurerm_container_app.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

3. `azurerm_container_app.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

   ```sh
   git grep -n <SEARCH_NAME>
   ```

   Expected: Each line that names it, with the file and line number. No output means no match in this repository.

4. `azurerm_container_app.x`: *Read.* Back up: save the app's settings.

   ```sh
   az containerapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --output yaml > <CONFIG_BACKUP_FILE>
   ```

   Expected: The command ends without an error and the file is not empty.

5. `azurerm_container_app.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

6. `azurerm_container_app.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

7. `azurerm_container_app.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

8. `azurerm_container_app.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

9. `azurerm_container_app.x`: *Read.* Check the address is no longer listed.

   ```sh
   terraform -chdir=envs/prod state list
   ```

   Expected: One address per line.

10. `azurerm_container_app.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

11. `azurerm_cosmosdb_account.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_cosmosdb_account.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

12. `azurerm_cosmosdb_account.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

13. `azurerm_cosmosdb_account.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

14. `azurerm_cosmosdb_account.x`: *Read.* Back up: check continuous backup is on. A deleted account can be restored only then. With periodic backup, export the data first.

    ```sh
    az cosmosdb show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <COSMOS_ACCOUNT_NAME> --query backupPolicy
    ```

    Expected: The policy type: Continuous or Periodic.

15. `azurerm_cosmosdb_account.x`: *Read.* Note the earliest restore time.

    ```sh
    az cosmosdb restorable-database-account list --subscription 00000000-0000-0000-0000-000000000001 --account-name <COSMOS_ACCOUNT_NAME>
    ```

    Expected: The account with its instance ID, creation time and oldest restorable time.

16. `azurerm_cosmosdb_account.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

17. `azurerm_cosmosdb_account.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

18. `azurerm_cosmosdb_account.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

19. `azurerm_cosmosdb_account.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

20. `azurerm_cosmosdb_account.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

21. `azurerm_cosmosdb_account.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

22. `azurerm_linux_function_app.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_linux_function_app.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

23. `azurerm_linux_function_app.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

24. `azurerm_linux_function_app.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

25. `azurerm_linux_function_app.x`: *Read.* Back up: save the app's configuration. Check that its code can be deployed again from the pipeline.

    ```sh
    az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <CONFIG_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file is not empty.

26. `azurerm_linux_function_app.x`: *Read.* Back up: save the app settings, which the command above leaves out.

    ```sh
    az functionapp config appsettings list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <SETTINGS_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file lists each setting with its value.

27. `azurerm_linux_function_app.x`: *Read.* Back up: save the connection strings.

    ```sh
    az webapp config connection-string list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <CONNECTIONS_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file holds the connection strings, or none if the app has none.

28. `azurerm_linux_function_app.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

29. `azurerm_linux_function_app.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

30. `azurerm_linux_function_app.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

31. `azurerm_linux_function_app.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

32. `azurerm_linux_function_app.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

33. `azurerm_linux_function_app.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

34. `azurerm_linux_virtual_machine.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_linux_virtual_machine.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

35. `azurerm_linux_virtual_machine.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

36. `azurerm_linux_virtual_machine.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

37. `azurerm_linux_virtual_machine.x`: *Read.* List the disks of the machine.

    ```sh
    az vm show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "storageProfile.{os:osDisk.name,data:dataDisks[].name}"
    ```

    Expected: The name of the OS disk and of each data disk.

38. `azurerm_linux_virtual_machine.x`: *Change.* Back up: snapshot each disk in the list.

    ```sh
    az snapshot create --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SAFETY_SNAPSHOT_ID> --source <DISK_NAME>
    ```

    Expected: The snapshot is returned with provisioningState Succeeded.

39. `azurerm_linux_virtual_machine.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

40. `azurerm_linux_virtual_machine.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

41. `azurerm_linux_virtual_machine.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

42. `azurerm_linux_virtual_machine.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

43. `azurerm_linux_virtual_machine.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

44. `azurerm_linux_virtual_machine.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

45. `azurerm_linux_web_app.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_linux_web_app.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

46. `azurerm_linux_web_app.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

47. `azurerm_linux_web_app.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

48. `azurerm_linux_web_app.x`: *Read.* Back up: save the app's configuration. Check that its code can be deployed again from the pipeline.

    ```sh
    az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <CONFIG_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file is not empty.

49. `azurerm_linux_web_app.x`: *Read.* Back up: save the app settings, which the command above leaves out.

    ```sh
    az webapp config appsettings list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <SETTINGS_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file lists each setting with its value.

50. `azurerm_linux_web_app.x`: *Read.* Back up: save the connection strings.

    ```sh
    az webapp config connection-string list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <CONNECTIONS_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file holds the connection strings, or none if the app has none.

51. `azurerm_linux_web_app.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

52. `azurerm_linux_web_app.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

53. `azurerm_linux_web_app.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

54. `azurerm_linux_web_app.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

55. `azurerm_linux_web_app.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

56. `azurerm_linux_web_app.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

57. `azurerm_managed_disk.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_managed_disk.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

58. `azurerm_managed_disk.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

59. `azurerm_managed_disk.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

60. `azurerm_managed_disk.x`: *Change.* Back up: take a last snapshot.

    ```sh
    az snapshot create --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SAFETY_SNAPSHOT_ID> --source <DISK_NAME>
    ```

    Expected: The snapshot is returned with provisioningState Succeeded.

61. `azurerm_managed_disk.x`: *Read.* Check it is listed.

    ```sh
    az snapshot list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --output table
    ```

    Expected: The snapshots of the resource group with their times.

62. `azurerm_managed_disk.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

63. `azurerm_managed_disk.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

64. `azurerm_managed_disk.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

65. `azurerm_managed_disk.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

66. `azurerm_managed_disk.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

67. `azurerm_managed_disk.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

68. `azurerm_mssql_database.app`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mssql_database.app
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

69. `azurerm_mssql_database.app`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

70. `azurerm_mssql_database.app`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

71. `azurerm_mssql_database.app`: *Change.* Back up: copy the database to a server that stays. Automated backups of a deleted server are lost.

    ```sh
    az sql db copy --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --dest-server <BACKUP_SERVER_NAME> --dest-name <BACKUP_DATABASE_NAME>
    ```

    Expected: The copy is returned without an error.

72. `azurerm_mssql_database.app`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

73. `azurerm_mssql_database.app`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

74. `azurerm_mssql_database.app`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

75. `azurerm_mssql_database.app`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

76. `azurerm_mssql_database.app`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

77. `azurerm_mssql_database.app`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

78. `azurerm_mssql_database.dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mssql_database.dr
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

79. `azurerm_mssql_database.dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

80. `azurerm_mssql_database.dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

81. `azurerm_mssql_database.dr`: *Change.* Back up: copy the database to a server that stays. Automated backups of a deleted server are lost.

    ```sh
    az sql db copy --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --dest-server <BACKUP_SERVER_NAME> --dest-name <BACKUP_DATABASE_NAME>
    ```

    Expected: The copy is returned without an error.

82. `azurerm_mssql_database.dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

83. `azurerm_mssql_database.dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

84. `azurerm_mssql_database.dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

85. `azurerm_mssql_database.dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

86. `azurerm_mssql_database.dr`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

87. `azurerm_mssql_database.dr`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

88. `azurerm_mssql_managed_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mssql_managed_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

89. `azurerm_mssql_managed_instance.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

90. `azurerm_mssql_managed_instance.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

91. `azurerm_mssql_managed_instance.x`: *Read.* List the databases to back up.

    ```sh
    az sql midb list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --managed-instance <MANAGED_INSTANCE_NAME> --output table
    ```

    Expected: The databases of the instance.

92. `azurerm_mssql_managed_instance.x`: Back up each one to blob storage with the T-SQL statement `BACKUP DATABASE`, using `WITH COPY_ONLY`, and check the file restores. It does not work for a database encrypted with a service-managed key.

93. `azurerm_mssql_managed_instance.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

94. `azurerm_mssql_managed_instance.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

95. `azurerm_mssql_managed_instance.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

96. `azurerm_mssql_managed_instance.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

97. `azurerm_mssql_managed_instance.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

98. `azurerm_mssql_managed_instance.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

99. `azurerm_mysql_flexible_server.cms`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mysql_flexible_server.cms
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

100. `azurerm_mysql_flexible_server.cms`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

101. `azurerm_mysql_flexible_server.cms`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

102. `azurerm_mysql_flexible_server.cms`: *Read.* Back up: dump each database to a file, from a machine that can reach the server. The server's own backups do not outlive it for long.

     ```sh
     mysqldump -h <DB_HOST> -u <DB_USER> -p --single-transaction --result-file=<DUMP_FILE> <DATABASE_NAME>
     ```

     Expected: It asks for the password, then ends with no error and the file is not empty.

103. `azurerm_mysql_flexible_server.cms`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

104. `azurerm_mysql_flexible_server.cms`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

105. `azurerm_mysql_flexible_server.cms`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

106. `azurerm_mysql_flexible_server.cms`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

107. `azurerm_mysql_flexible_server.cms`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

108. `azurerm_mysql_flexible_server.cms`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

109. `azurerm_mysql_flexible_server.dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_mysql_flexible_server.dr
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

110. `azurerm_mysql_flexible_server.dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

111. `azurerm_mysql_flexible_server.dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

112. `azurerm_mysql_flexible_server.dr`: *Read.* Back up: dump each database to a file, from a machine that can reach the server. The server's own backups do not outlive it for long.

     ```sh
     mysqldump -h <DB_HOST> -u <DB_USER> -p --single-transaction --result-file=<DUMP_FILE> <DATABASE_NAME>
     ```

     Expected: It asks for the password, then ends with no error and the file is not empty.

113. `azurerm_mysql_flexible_server.dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

114. `azurerm_mysql_flexible_server.dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

115. `azurerm_mysql_flexible_server.dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

116. `azurerm_mysql_flexible_server.dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

117. `azurerm_mysql_flexible_server.dr`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

118. `azurerm_mysql_flexible_server.dr`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

119. `azurerm_postgresql_flexible_server.dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_postgresql_flexible_server.dr
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

120. `azurerm_postgresql_flexible_server.dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

121. `azurerm_postgresql_flexible_server.dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

122. `azurerm_postgresql_flexible_server.dr`: *Read.* Back up: dump each database to a file, from a machine that can reach the server. The server's own backups do not outlive it for long.

     ```sh
     pg_dump --host <DB_HOST> --username <DB_USER> --format custom --file <DUMP_FILE> <DATABASE_NAME>
     ```

     Expected: The command ends with no output and the file is not empty.

123. `azurerm_postgresql_flexible_server.dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

124. `azurerm_postgresql_flexible_server.dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

125. `azurerm_postgresql_flexible_server.dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

126. `azurerm_postgresql_flexible_server.dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

127. `azurerm_postgresql_flexible_server.dr`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

128. `azurerm_postgresql_flexible_server.dr`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

129. `azurerm_postgresql_flexible_server.orders`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_postgresql_flexible_server.orders
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

130. `azurerm_postgresql_flexible_server.orders`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

131. `azurerm_postgresql_flexible_server.orders`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

132. `azurerm_postgresql_flexible_server.orders`: *Read.* Back up: dump each database to a file, from a machine that can reach the server. The server's own backups do not outlive it for long.

     ```sh
     pg_dump --host <DB_HOST> --username <DB_USER> --format custom --file <DUMP_FILE> <DATABASE_NAME>
     ```

     Expected: The command ends with no output and the file is not empty.

133. `azurerm_postgresql_flexible_server.orders`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

134. `azurerm_postgresql_flexible_server.orders`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

135. `azurerm_postgresql_flexible_server.orders`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

136. `azurerm_postgresql_flexible_server.orders`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

137. `azurerm_postgresql_flexible_server.orders`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

138. `azurerm_postgresql_flexible_server.orders`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

139. `azurerm_redis_cache.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_redis_cache.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

140. `azurerm_redis_cache.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

141. `azurerm_redis_cache.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

142. `azurerm_redis_cache.x`: *Change.* Back up: export the data to blob storage. This needs the Premium or Enterprise tier; without it, the data cannot be saved.

     ```sh
     az redis export --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REDIS_NAME> --prefix <EXPORT_PREFIX> --container <BLOB_CONTAINER_URL> --preferred-data-archive-auth-method ManagedIdentity
     ```

     Expected: The command ends without an error, and the export is in the container.

143. `azurerm_redis_cache.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

144. `azurerm_redis_cache.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

145. `azurerm_redis_cache.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

146. `azurerm_redis_cache.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

147. `azurerm_redis_cache.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

148. `azurerm_redis_cache.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

149. `azurerm_storage_account.data`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_storage_account.data
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

150. `azurerm_storage_account.data`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

151. `azurerm_storage_account.data`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

152. `azurerm_storage_account.data`: *Read.* Back up: download the blobs, container by container. Queues, tables and file shares need their own copy.

     ```sh
     az storage blob download-batch --account-name <STORAGE_ACCOUNT_NAME> --source <CONTAINER_NAME> --destination <BACKUP_DIR> --auth-mode login
     ```

     Expected: The downloaded blobs are listed, with no error.

153. `azurerm_storage_account.data`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

154. `azurerm_storage_account.data`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

155. `azurerm_storage_account.data`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

156. `azurerm_storage_account.data`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

157. `azurerm_storage_account.data`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

158. `azurerm_storage_account.data`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

159. `azurerm_storage_account.data_dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_storage_account.data_dr
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

160. `azurerm_storage_account.data_dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

161. `azurerm_storage_account.data_dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

162. `azurerm_storage_account.data_dr`: *Read.* Back up: download the blobs, container by container. Queues, tables and file shares need their own copy.

     ```sh
     az storage blob download-batch --account-name <STORAGE_ACCOUNT_NAME> --source <CONTAINER_NAME> --destination <BACKUP_DIR> --auth-mode login
     ```

     Expected: The downloaded blobs are listed, with no error.

163. `azurerm_storage_account.data_dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

164. `azurerm_storage_account.data_dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

165. `azurerm_storage_account.data_dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

166. `azurerm_storage_account.data_dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

167. `azurerm_storage_account.data_dr`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

168. `azurerm_storage_account.data_dr`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

169. `azurerm_windows_function_app.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_windows_function_app.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

170. `azurerm_windows_function_app.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

171. `azurerm_windows_function_app.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

172. `azurerm_windows_function_app.x`: *Read.* Back up: save the app's configuration. Check that its code can be deployed again from the pipeline.

     ```sh
     az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <CONFIG_BACKUP_FILE>
     ```

     Expected: The command ends without an error and the file is not empty.

173. `azurerm_windows_function_app.x`: *Read.* Back up: save the app settings, which the command above leaves out.

     ```sh
     az functionapp config appsettings list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <SETTINGS_BACKUP_FILE>
     ```

     Expected: The command ends without an error and the file lists each setting with its value.

174. `azurerm_windows_function_app.x`: *Read.* Back up: save the connection strings.

     ```sh
     az webapp config connection-string list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> > <CONNECTIONS_BACKUP_FILE>
     ```

     Expected: The command ends without an error and the file holds the connection strings, or none if the app has none.

175. `azurerm_windows_function_app.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

176. `azurerm_windows_function_app.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

177. `azurerm_windows_function_app.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

178. `azurerm_windows_function_app.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

179. `azurerm_windows_function_app.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

180. `azurerm_windows_function_app.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

181. `azurerm_windows_virtual_machine.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_windows_virtual_machine.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

182. `azurerm_windows_virtual_machine.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

183. `azurerm_windows_virtual_machine.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

184. `azurerm_windows_virtual_machine.x`: *Read.* List the disks of the machine.

     ```sh
     az vm show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "storageProfile.{os:osDisk.name,data:dataDisks[].name}"
     ```

     Expected: The name of the OS disk and of each data disk.

185. `azurerm_windows_virtual_machine.x`: *Change.* Back up: snapshot each disk in the list.

     ```sh
     az snapshot create --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SAFETY_SNAPSHOT_ID> --source <DISK_NAME>
     ```

     Expected: The snapshot is returned with provisioningState Succeeded.

186. `azurerm_windows_virtual_machine.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

187. `azurerm_windows_virtual_machine.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

188. `azurerm_windows_virtual_machine.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

189. `azurerm_windows_virtual_machine.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

190. `azurerm_windows_virtual_machine.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

191. `azurerm_windows_virtual_machine.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

192. `azurerm_windows_web_app.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show azurerm_windows_web_app.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

193. `azurerm_windows_web_app.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

194. `azurerm_windows_web_app.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

195. `azurerm_windows_web_app.x`: *Read.* Back up: save the app's configuration. Check that its code can be deployed again from the pipeline.

     ```sh
     az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <CONFIG_BACKUP_FILE>
     ```

     Expected: The command ends without an error and the file is not empty.

196. `azurerm_windows_web_app.x`: *Read.* Back up: save the app settings, which the command above leaves out.

     ```sh
     az webapp config appsettings list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <SETTINGS_BACKUP_FILE>
     ```

     Expected: The command ends without an error and the file lists each setting with its value.

197. `azurerm_windows_web_app.x`: *Read.* Back up: save the connection strings.

     ```sh
     az webapp config connection-string list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> > <CONNECTIONS_BACKUP_FILE>
     ```

     Expected: The command ends without an error and the file holds the connection strings, or none if the app has none.

198. `azurerm_windows_web_app.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

199. `azurerm_windows_web_app.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

200. `azurerm_windows_web_app.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

201. `azurerm_windows_web_app.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

202. `azurerm_windows_web_app.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

203. `azurerm_windows_web_app.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_container_app.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_container_app.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

2. `azurerm_container_app.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

3. `azurerm_cosmosdb_account.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_cosmosdb_account.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `azurerm_cosmosdb_account.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

5. `azurerm_linux_function_app.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_linux_function_app.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

6. `azurerm_linux_function_app.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

7. `azurerm_linux_virtual_machine.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_linux_virtual_machine.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

8. `azurerm_linux_virtual_machine.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

9. `azurerm_linux_web_app.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_linux_web_app.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

10. `azurerm_linux_web_app.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

11. `azurerm_managed_disk.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_managed_disk.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

12. `azurerm_managed_disk.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

13. `azurerm_mssql_database.app`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mssql_database.app <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

14. `azurerm_mssql_database.app`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

15. `azurerm_mssql_database.dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mssql_database.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

16. `azurerm_mssql_database.dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

17. `azurerm_mssql_managed_instance.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mssql_managed_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

18. `azurerm_mssql_managed_instance.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

19. `azurerm_mysql_flexible_server.cms`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mysql_flexible_server.cms <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

20. `azurerm_mysql_flexible_server.cms`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

21. `azurerm_mysql_flexible_server.dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mysql_flexible_server.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

22. `azurerm_mysql_flexible_server.dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

23. `azurerm_postgresql_flexible_server.dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

24. `azurerm_postgresql_flexible_server.dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

25. `azurerm_postgresql_flexible_server.orders`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.orders <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

26. `azurerm_postgresql_flexible_server.orders`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

27. `azurerm_redis_cache.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_redis_cache.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

28. `azurerm_redis_cache.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

29. `azurerm_storage_account.data`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_storage_account.data <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

30. `azurerm_storage_account.data`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

31. `azurerm_storage_account.data_dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_storage_account.data_dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

32. `azurerm_storage_account.data_dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

33. `azurerm_windows_function_app.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_windows_function_app.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

34. `azurerm_windows_function_app.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

35. `azurerm_windows_virtual_machine.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_windows_virtual_machine.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

36. `azurerm_windows_virtual_machine.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

37. `azurerm_windows_web_app.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_windows_web_app.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

38. `azurerm_windows_web_app.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.
