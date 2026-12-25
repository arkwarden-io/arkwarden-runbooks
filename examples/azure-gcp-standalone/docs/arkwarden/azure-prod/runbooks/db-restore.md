# Restore a managed database

Restore into a new database from a backup or a point in time, check it, then move traffic and the Terraform address to it. The live database is never overwritten.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.postgres.azurerm_postgresql_flexible_server.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: The live database keeps serving while the copy is restored. The cut-over interrupts the application, and writes made after the restore point are not in the copy.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read and write the state; read the root module's resources through its providers
- Azure: `Microsoft.DBforPostgreSQL/checkNameAvailability/action`, `Microsoft.DBforPostgreSQL/flexibleServers/read`, `Microsoft.DBforPostgreSQL/flexibleServers/write`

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

1. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Confirm Terraform tracks the server you are about to restore.

   ```sh
   terraform -chdir=envs/azure-prod state show module.postgres.azurerm_postgresql_flexible_server.this
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Read the backup retention and the earliest restore time.

   ```sh
   az postgres flexible-server show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <SERVER_NAME> --query backup --output yaml
   ```

   Expected: The retention in days and the earliest restore date are shown.

3. `module.postgres.azurerm_postgresql_flexible_server.this`: *Change.* Restore to a new server at a time just before the damage. The command waits until the server exists.

   ```sh
   az postgres flexible-server restore --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --source-server <SERVER_NAME> --restore-time <RESTORE_TIME_UTC>
   ```

   Expected: The new server is returned without an error.

4. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Check the new server is ready and note its host name.

   ```sh
   az postgres flexible-server show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <RESTORED_SERVER_NAME> --query "{state:state,fqdn:fullyQualifiedDomainName}" --output yaml
   ```

   Expected: The state is Ready and a host name is shown.

5. `module.postgres.azurerm_postgresql_flexible_server.this`: Compare firewall rules, private DNS and server parameters with the source server. Check row counts and the newest rows.

6. `module.postgres.azurerm_postgresql_flexible_server.this`: Cut over: point the application at the new host name, then watch error rates.

7. `module.postgres.azurerm_postgresql_flexible_server.this`: *Change.* Terraform: release the address from the old server. It keeps running; delete it by hand once the new one has carried traffic.

   ```sh
   terraform -chdir=envs/azure-prod state rm module.postgres.azurerm_postgresql_flexible_server.this
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

8. `module.postgres.azurerm_postgresql_flexible_server.this`: *Change.* Import the restored server under the same address. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/azure-prod import module.postgres.azurerm_postgresql_flexible_server.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

9. `module.postgres.azurerm_postgresql_flexible_server.this`: Change the name in the code to the restored one, and any setting the restore changed.

10. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Plan: expect no changes. A diff means the code and the restored server disagree: fix the code, not the server.

    ```sh
    terraform -chdir=envs/azure-prod plan -target=module.postgres.azurerm_postgresql_flexible_server.this
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

11. `module.postgres.azurerm_postgresql_flexible_server.this`: *Read.* Terraform: plan the whole root module. The targeted plan above hides what depends on the server, such as cluster instances, replicas and parameter or subnet groups. Exit code 2 means a diff: read every replace or destroy among those dependents, and fix the code or import them, before anything is applied.

    ```sh
    terraform -chdir=envs/azure-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.postgres.azurerm_postgresql_flexible_server.this`: Point the application back at the old server. Do this first; it is the only step that restores service. What was written to the restored server since the cut-over is not in the old one: copy across what matters.

2. `module.postgres.azurerm_postgresql_flexible_server.this`: *Change.* Release the address from the restored server.

   ```sh
   terraform -chdir=envs/azure-prod state rm module.postgres.azurerm_postgresql_flexible_server.this
   ```

   Expected: Terraform reports that it removed one resource instance. The resource itself keeps running.

3. `module.postgres.azurerm_postgresql_flexible_server.this`: *Change.* Import the old server back under the address, and revert the code change. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/azure-prod import module.postgres.azurerm_postgresql_flexible_server.this <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".
