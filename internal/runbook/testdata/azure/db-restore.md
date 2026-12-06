# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `azurerm_mssql_database.app`
- `azurerm_mysql_flexible_server.cms`
- `azurerm_postgresql_flexible_server.orders`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<DATABASE_NAME>` | Name of the live Azure SQL database. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<RESTORED_DATABASE_NAME>` | Name for the restored database. It must not exist yet. |
| `<RESTORED_SERVER_NAME>` | Name for the restored flexible server. It must not exist yet. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SERVER_NAME>` | Name of the live flexible server. |
| `<SQL_SERVER_NAME>` | Name of the Azure SQL logical server. |

## Steps

1. `azurerm_mssql_database.app`: Confirm Terraform tracks the database you are about to restore.

   ```sh
   terraform -chdir=envs/prod state show azurerm_mssql_database.app
   ```

2. `azurerm_mssql_database.app`: Read the earliest time you can restore to.

   ```sh
   az sql db show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --query earliestRestoreDate --output tsv
   ```

3. `azurerm_mssql_database.app`: Restore into a new database on the same server at a time just before the damage. The time is UTC.

   ```sh
   az sql db restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME> --dest-name <RESTORED_DATABASE_NAME> --time <RESTORE_TIME_UTC>
   ```

4. `azurerm_mssql_database.app`: Wait for the status to read Online. Check row counts and the newest rows before the application uses it.

   ```sh
   az sql db show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <RESTORED_DATABASE_NAME> --query status --output tsv
   ```

5. `azurerm_mssql_database.app`: Cut over: point the connection string at the restored database, then watch error rates.

6. `azurerm_mssql_database.app`: Terraform: release the address from the old database. It keeps running; delete it by hand once the new one has carried traffic.

   ```sh
   terraform -chdir=envs/prod state rm azurerm_mssql_database.app
   ```

7. `azurerm_mssql_database.app`: Import the restored database under the same address. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import azurerm_mssql_database.app <IMPORT_ID>
   ```

8. `azurerm_mssql_database.app`: Change the name in the code to the restored one, and any setting the restore changed.

9. `azurerm_mssql_database.app`: Plan: expect no changes. A diff means the code and the restored database disagree: fix the code, not the database.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_mssql_database.app
   ```

10. `azurerm_mssql_database.app`: Terraform: plan the whole root module. The targeted plan above hides what depends on the database, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

11. `azurerm_mssql_database.app`: Rollback: point the application back at the old database's endpoint. Do this first; it is the only step that restores service.

12. `azurerm_mssql_database.app`: Rollback: release the address from the restored database.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_mssql_database.app
    ```

13. `azurerm_mssql_database.app`: Rollback: import the old database back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mssql_database.app <IMPORT_ID>
    ```

14. `azurerm_mysql_flexible_server.cms`: Confirm Terraform tracks the server you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_mysql_flexible_server.cms
    ```

15. `azurerm_mysql_flexible_server.cms`: Read the backup retention and the earliest restore time.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
    ```

16. `azurerm_mysql_flexible_server.cms`: Restore to a new server at a time just before the damage. The command waits until the server exists.

    ```sh
    az mysql flexible-server restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
    ```

17. `azurerm_mysql_flexible_server.cms`: Check the new server is ready and note its host name.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
    ```

18. `azurerm_mysql_flexible_server.cms`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

19. `azurerm_mysql_flexible_server.cms`: Cut over: point the application at the new host name, then watch error rates.

20. `azurerm_mysql_flexible_server.cms`: Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_mysql_flexible_server.cms
    ```

21. `azurerm_mysql_flexible_server.cms`: Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mysql_flexible_server.cms <IMPORT_ID>
    ```

22. `azurerm_mysql_flexible_server.cms`: Change the name in the code to the restored one, and any setting the restore changed.

23. `azurerm_mysql_flexible_server.cms`: Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_mysql_flexible_server.cms
    ```

24. `azurerm_mysql_flexible_server.cms`: Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

25. `azurerm_mysql_flexible_server.cms`: Rollback: point the application back at the old server's endpoint. Do this first; it is the only step that restores service.

26. `azurerm_mysql_flexible_server.cms`: Rollback: release the address from the restored server.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_mysql_flexible_server.cms
    ```

27. `azurerm_mysql_flexible_server.cms`: Rollback: import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_mysql_flexible_server.cms <IMPORT_ID>
    ```

28. `azurerm_postgresql_flexible_server.orders`: Confirm Terraform tracks the server you are about to restore.

    ```sh
    terraform -chdir=envs/prod state show azurerm_postgresql_flexible_server.orders
    ```

29. `azurerm_postgresql_flexible_server.orders`: Read the backup retention and the earliest restore time.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
    ```

30. `azurerm_postgresql_flexible_server.orders`: Restore to a new server at a time just before the damage. The command waits until the server exists.

    ```sh
    az postgres flexible-server restore --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
    ```

31. `azurerm_postgresql_flexible_server.orders`: Check the new server is ready and note its host name.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
    ```

32. `azurerm_postgresql_flexible_server.orders`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

33. `azurerm_postgresql_flexible_server.orders`: Cut over: point the application at the new host name, then watch error rates.

34. `azurerm_postgresql_flexible_server.orders`: Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_postgresql_flexible_server.orders
    ```

35. `azurerm_postgresql_flexible_server.orders`: Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.orders <IMPORT_ID>
    ```

36. `azurerm_postgresql_flexible_server.orders`: Change the name in the code to the restored one, and any setting the restore changed.

37. `azurerm_postgresql_flexible_server.orders`: Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_postgresql_flexible_server.orders
    ```

38. `azurerm_postgresql_flexible_server.orders`: Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

39. `azurerm_postgresql_flexible_server.orders`: Rollback: point the application back at the old server's endpoint. Do this first; it is the only step that restores service.

40. `azurerm_postgresql_flexible_server.orders`: Rollback: release the address from the restored server.

    ```sh
    terraform -chdir=envs/prod state rm azurerm_postgresql_flexible_server.orders
    ```

41. `azurerm_postgresql_flexible_server.orders`: Rollback: import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import azurerm_postgresql_flexible_server.orders <IMPORT_ID>
    ```
