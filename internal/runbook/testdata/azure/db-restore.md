# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_mssql_database.app`
- `azurerm_mssql_database.dr`
- `azurerm_mysql_flexible_server.cms`
- `azurerm_mysql_flexible_server.dr`
- `azurerm_postgresql_flexible_server.dr`
- `azurerm_postgresql_flexible_server.orders`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: The live database keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read and write the state; read the root module's resources through its providers
- Azure: `Microsoft.DBforMySQL/flexibleServers/read`, `Microsoft.DBforMySQL/flexibleServers/write`, `Microsoft.DBforMySQL/locations/capabilities/read`, `Microsoft.DBforMySQL/locations/checkNameAvailability/action`, `Microsoft.DBforPostgreSQL/checkNameAvailability/action`, `Microsoft.DBforPostgreSQL/flexibleServers/read`, `Microsoft.DBforPostgreSQL/flexibleServers/write`, `Microsoft.Sql/servers/databases/read`, `Microsoft.Sql/servers/databases/write`, `Microsoft.Sql/servers/read`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<DATABASE_NAME>` | Name of the live database. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<RESTORED_DATABASE_NAME>` | Name for the restored database. It must not exist yet. |
| `<RESTORED_SERVER_NAME>` | Name for the restored flexible server. It must not exist yet. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SERVER_NAME>` | Name of the live flexible server. |
| `<SQL_SERVER_NAME>` | Name of the Azure SQL logical server. |

## Steps

1. `azurerm_mssql_database.app`: *Read.* Confirm Terraform tracks the database you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show azurerm_mssql_database.app
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `azurerm_mssql_database.app`: *Read.* Read the earliest time you can restore to.

   ```sh
   az sql db show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --query earliestRestoreDate --output tsv
   ```

   Expected: A date and time is printed, earlier than the damage.

3. `azurerm_mssql_database.app`: *Change.* Restore into a new database on the same server at a time just before the damage. The time is UTC.

   ```sh
   az sql db restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --dest-name <RESTORED_DATABASE_NAME> --time <RESTORE_TIME_UTC>
   ```

   Expected: The restored database is returned without an error.

4. `azurerm_mssql_database.app`: *Read.* Wait for the status to read Online. Check row counts and the newest rows before the application uses it.

   ```sh
   az sql db show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <RESTORED_DATABASE_NAME> --query status --output tsv
   ```

   Expected: Online is printed.

5. `azurerm_mssql_database.app`: Cut over: point the connection string at the restored database, then watch error rates.

6. `azurerm_mssql_database.app`: *Change.* Terraform: release the address from the old database. It keeps running; delete it by hand once the new one has carried traffic.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_mssql_database.app
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

7. `azurerm_mssql_database.app`: *Change.* Import the restored database under the same address. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_mssql_database.app <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

8. `azurerm_mssql_database.app`: Change the name in the code to the restored one, and any setting the restore changed.

9. `azurerm_mssql_database.app`: *Read.* Plan: expect no changes. A diff means the code and the restored database disagree: fix the code, not the database.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_mssql_database.app
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

10. `azurerm_mssql_database.app`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the database, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

11. `azurerm_mssql_database.dr`: *Read.* Confirm Terraform tracks the database you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mssql_database.dr
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

12. `azurerm_mssql_database.dr`: *Read.* Read the earliest time you can restore to.

    ```sh
    az sql db show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --query earliestRestoreDate --output tsv
    ```

    Expected: A date and time is printed, earlier than the damage.

13. `azurerm_mssql_database.dr`: *Change.* Restore into a new database on the same server at a time just before the damage. The time is UTC.

    ```sh
    az sql db restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --dest-name <RESTORED_DATABASE_NAME> --time <RESTORE_TIME_UTC>
    ```

    Expected: The restored database is returned without an error.

14. `azurerm_mssql_database.dr`: *Read.* Wait for the status to read Online. Check row counts and the newest rows before the application uses it.

    ```sh
    az sql db show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <RESTORED_DATABASE_NAME> --query status --output tsv
    ```

    Expected: Online is printed.

15. `azurerm_mssql_database.dr`: Cut over: point the connection string at the restored database, then watch error rates.

16. `azurerm_mssql_database.dr`: *Change.* Terraform: release the address from the old database. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_mssql_database.dr
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

17. `azurerm_mssql_database.dr`: *Change.* Import the restored database under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mssql_database.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

18. `azurerm_mssql_database.dr`: Change the name in the code to the restored one, and any setting the restore changed.

19. `azurerm_mssql_database.dr`: *Read.* Plan: expect no changes. A diff means the code and the restored database disagree: fix the code, not the database.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_mssql_database.dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

20. `azurerm_mssql_database.dr`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the database, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

21. `azurerm_mysql_flexible_server.cms`: *Read.* Confirm Terraform tracks the server you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mysql_flexible_server.cms
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

22. `azurerm_mysql_flexible_server.cms`: *Read.* Read the backup retention and the earliest restore time.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
    ```

    Expected: The retention in days and the earliest restore date are shown.

23. `azurerm_mysql_flexible_server.cms`: *Change.* Restore to a new server at a time just before the damage. The command waits until the server exists.

    ```sh
    az mysql flexible-server restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
    ```

    Expected: The new server is returned without an error.

24. `azurerm_mysql_flexible_server.cms`: *Read.* Check the new server is ready and note its host name.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
    ```

    Expected: The state is Ready and a host name is shown.

25. `azurerm_mysql_flexible_server.cms`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

26. `azurerm_mysql_flexible_server.cms`: Cut over: point the application at the new host name, then watch error rates.

27. `azurerm_mysql_flexible_server.cms`: *Change.* Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_mysql_flexible_server.cms
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

28. `azurerm_mysql_flexible_server.cms`: *Change.* Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mysql_flexible_server.cms <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

29. `azurerm_mysql_flexible_server.cms`: Change the name in the code to the restored one, and any setting the restore changed.

30. `azurerm_mysql_flexible_server.cms`: *Read.* Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_mysql_flexible_server.cms
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

31. `azurerm_mysql_flexible_server.cms`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

32. `azurerm_mysql_flexible_server.dr`: *Read.* Confirm Terraform tracks the server you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mysql_flexible_server.dr
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

33. `azurerm_mysql_flexible_server.dr`: *Read.* Read the backup retention and the earliest restore time.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
    ```

    Expected: The retention in days and the earliest restore date are shown.

34. `azurerm_mysql_flexible_server.dr`: *Change.* Restore to a new server at a time just before the damage. The command waits until the server exists.

    ```sh
    az mysql flexible-server restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
    ```

    Expected: The new server is returned without an error.

35. `azurerm_mysql_flexible_server.dr`: *Read.* Check the new server is ready and note its host name.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
    ```

    Expected: The state is Ready and a host name is shown.

36. `azurerm_mysql_flexible_server.dr`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

37. `azurerm_mysql_flexible_server.dr`: Cut over: point the application at the new host name, then watch error rates.

38. `azurerm_mysql_flexible_server.dr`: *Change.* Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_mysql_flexible_server.dr
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

39. `azurerm_mysql_flexible_server.dr`: *Change.* Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mysql_flexible_server.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

40. `azurerm_mysql_flexible_server.dr`: Change the name in the code to the restored one, and any setting the restore changed.

41. `azurerm_mysql_flexible_server.dr`: *Read.* Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_mysql_flexible_server.dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

42. `azurerm_mysql_flexible_server.dr`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

43. `azurerm_postgresql_flexible_server.dr`: *Read.* Confirm Terraform tracks the server you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_postgresql_flexible_server.dr
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

44. `azurerm_postgresql_flexible_server.dr`: *Read.* Read the backup retention and the earliest restore time.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
    ```

    Expected: The retention in days and the earliest restore date are shown.

45. `azurerm_postgresql_flexible_server.dr`: *Change.* Restore to a new server at a time just before the damage. The command waits until the server exists.

    ```sh
    az postgres flexible-server restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
    ```

    Expected: The new server is returned without an error.

46. `azurerm_postgresql_flexible_server.dr`: *Read.* Check the new server is ready and note its host name.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
    ```

    Expected: The state is Ready and a host name is shown.

47. `azurerm_postgresql_flexible_server.dr`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

48. `azurerm_postgresql_flexible_server.dr`: Cut over: point the application at the new host name, then watch error rates.

49. `azurerm_postgresql_flexible_server.dr`: *Change.* Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_postgresql_flexible_server.dr
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

50. `azurerm_postgresql_flexible_server.dr`: *Change.* Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

51. `azurerm_postgresql_flexible_server.dr`: Change the name in the code to the restored one, and any setting the restore changed.

52. `azurerm_postgresql_flexible_server.dr`: *Read.* Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_postgresql_flexible_server.dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

53. `azurerm_postgresql_flexible_server.dr`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

54. `azurerm_postgresql_flexible_server.orders`: *Read.* Confirm Terraform tracks the server you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_postgresql_flexible_server.orders
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

55. `azurerm_postgresql_flexible_server.orders`: *Read.* Read the backup retention and the earliest restore time.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
    ```

    Expected: The retention in days and the earliest restore date are shown.

56. `azurerm_postgresql_flexible_server.orders`: *Change.* Restore to a new server at a time just before the damage. The command waits until the server exists.

    ```sh
    az postgres flexible-server restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
    ```

    Expected: The new server is returned without an error.

57. `azurerm_postgresql_flexible_server.orders`: *Read.* Check the new server is ready and note its host name.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
    ```

    Expected: The state is Ready and a host name is shown.

58. `azurerm_postgresql_flexible_server.orders`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

59. `azurerm_postgresql_flexible_server.orders`: Cut over: point the application at the new host name, then watch error rates.

60. `azurerm_postgresql_flexible_server.orders`: *Change.* Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_postgresql_flexible_server.orders
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

61. `azurerm_postgresql_flexible_server.orders`: *Change.* Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.orders <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

62. `azurerm_postgresql_flexible_server.orders`: Change the name in the code to the restored one, and any setting the restore changed.

63. `azurerm_postgresql_flexible_server.orders`: *Read.* Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_postgresql_flexible_server.orders
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

64. `azurerm_postgresql_flexible_server.orders`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_mssql_database.app`: Point the application back at the old database. Do this first; it is the only step that restores service. What was written to the restored database since the cut-over is not in the old one: copy across what matters.

2. `azurerm_mssql_database.app`: *Change.* Release the address from the restored database.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_mssql_database.app
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

3. `azurerm_mssql_database.app`: *Change.* Import the old database back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_mssql_database.app <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `azurerm_mssql_database.dr`: Point the application back at the old database. Do this first; it is the only step that restores service. What was written to the restored database since the cut-over is not in the old one: copy across what matters.

5. `azurerm_mssql_database.dr`: *Change.* Release the address from the restored database.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_mssql_database.dr
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

6. `azurerm_mssql_database.dr`: *Change.* Import the old database back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_mssql_database.dr <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

7. `azurerm_mysql_flexible_server.cms`: Point the application back at the old server. Do this first; it is the only step that restores service. What was written to the restored server since the cut-over is not in the old one: copy across what matters.

8. `azurerm_mysql_flexible_server.cms`: *Change.* Release the address from the restored server.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_mysql_flexible_server.cms
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

9. `azurerm_mysql_flexible_server.cms`: *Change.* Import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_mysql_flexible_server.cms <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

10. `azurerm_mysql_flexible_server.dr`: Point the application back at the old server. Do this first; it is the only step that restores service. What was written to the restored server since the cut-over is not in the old one: copy across what matters.

11. `azurerm_mysql_flexible_server.dr`: *Change.* Release the address from the restored server.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_mysql_flexible_server.dr
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

12. `azurerm_mysql_flexible_server.dr`: *Change.* Import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mysql_flexible_server.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

13. `azurerm_postgresql_flexible_server.dr`: Point the application back at the old server. Do this first; it is the only step that restores service. What was written to the restored server since the cut-over is not in the old one: copy across what matters.

14. `azurerm_postgresql_flexible_server.dr`: *Change.* Release the address from the restored server.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_postgresql_flexible_server.dr
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

15. `azurerm_postgresql_flexible_server.dr`: *Change.* Import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

16. `azurerm_postgresql_flexible_server.orders`: Point the application back at the old server. Do this first; it is the only step that restores service. What was written to the restored server since the cut-over is not in the old one: copy across what matters.

17. `azurerm_postgresql_flexible_server.orders`: *Change.* Release the address from the restored server.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_postgresql_flexible_server.orders
    ```

    Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

18. `azurerm_postgresql_flexible_server.orders`: *Change.* Import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.orders <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".
