# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.postgres.azurerm_postgresql_flexible_server.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<RESTORED_SERVER_NAME>` | Name for the restored flexible server. It must not exist yet. |
| `<RESTORE_TIME_UTC>` | UTC time to restore to, ISO 8601 such as 2026-12-05T09:30:00Z, inside the retention window. |
| `<SERVER_NAME>` | Name of the live flexible server. |
| `<SUBSCRIPTION_ID>` | Azure subscription ID or name; the model does not carry one for this resource. |

## Steps

1. `module.postgres.azurerm_postgresql_flexible_server.this`: Confirm Terraform tracks the server you are about to restore.

   ```sh
   terraform -chdir=envs/azure-prod state show module.postgres.azurerm_postgresql_flexible_server.this
   ```

2. `module.postgres.azurerm_postgresql_flexible_server.this`: Read the backup retention and the earliest restore time.

   ```sh
   az postgres flexible-server show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
   ```

3. `module.postgres.azurerm_postgresql_flexible_server.this`: Restore to a new server at a time just before the damage. The command waits until the server exists.

   ```sh
   az postgres flexible-server restore --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
   ```

4. `module.postgres.azurerm_postgresql_flexible_server.this`: Check the new server is ready and note its host name.

   ```sh
   az postgres flexible-server show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
   ```

5. `module.postgres.azurerm_postgresql_flexible_server.this`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

6. `module.postgres.azurerm_postgresql_flexible_server.this`: Cut over: point the application at the new host name, then watch error rates.

7. `module.postgres.azurerm_postgresql_flexible_server.this`: Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

   ```sh
   terraform -chdir=envs/azure-prod state rm module.postgres.azurerm_postgresql_flexible_server.this
   ```

8. `module.postgres.azurerm_postgresql_flexible_server.this`: Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/azure-prod import module.postgres.azurerm_postgresql_flexible_server.this <IMPORT_ID>
   ```

9. `module.postgres.azurerm_postgresql_flexible_server.this`: Change the name in the code to the restored one, and any setting the restore changed.

10. `module.postgres.azurerm_postgresql_flexible_server.this`: Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/azure-prod plan -target=module.postgres.azurerm_postgresql_flexible_server.this
    ```

11. `module.postgres.azurerm_postgresql_flexible_server.this`: Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/azure-prod plan -detailed-exitcode
    ```

12. `module.postgres.azurerm_postgresql_flexible_server.this`: Rollback: point the application back at the old server's endpoint. Do this first; it is the only step that restores service.

13. `module.postgres.azurerm_postgresql_flexible_server.this`: Rollback: release the address from the restored server.

    ```sh
    terraform -chdir=envs/azure-prod state rm module.postgres.azurerm_postgresql_flexible_server.this
    ```

14. `module.postgres.azurerm_postgresql_flexible_server.this`: Rollback: import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/azure-prod import module.postgres.azurerm_postgresql_flexible_server.this <IMPORT_ID>
    ```
