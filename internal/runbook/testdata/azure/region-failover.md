# Fail over to another region

Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_mssql_database.app`
- `azurerm_mssql_database.dr`
- `azurerm_mssql_failover_group.app`
- `azurerm_mysql_flexible_server.cms`
- `azurerm_mysql_flexible_server.dr`
- `azurerm_postgresql_flexible_server.dr`
- `azurerm_postgresql_flexible_server.orders`
- `azurerm_storage_account.data`
- `azurerm_storage_account.data_dr`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: An interruption for clients until DNS answers change. Writes not yet replicated are lost, and promoting a replica cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Azure: `Microsoft.DBforMySQL/flexibleServers/read`, `Microsoft.DBforMySQL/flexibleServers/write`, `Microsoft.DBforPostgreSQL/flexibleServers/read`, `Microsoft.DBforPostgreSQL/flexibleServers/write`, `Microsoft.Network/trafficManagerProfiles/externalEndpoints/read` (or azureEndpoints or nestedEndpoints, as the endpoint is), `Microsoft.Network/trafficManagerProfiles/externalEndpoints/write` (or azureEndpoints or nestedEndpoints, as the endpoint is), `Microsoft.Network/trafficManagerProfiles/read`, `Microsoft.Sql/servers/databases/replicationLinks/failover/action`, `Microsoft.Sql/servers/databases/replicationLinks/forceFailoverAllowDataLoss/action`, `Microsoft.Sql/servers/databases/replicationLinks/read`, `Microsoft.Sql/servers/failoverGroups/failover/action`, `Microsoft.Sql/servers/failoverGroups/forceFailoverAllowDataLoss/action`, `Microsoft.Sql/servers/failoverGroups/read`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<DATABASE_NAME>` | Name of the live database. |
| `<ENDPOINT_NAME>` | Name of the Traffic Manager endpoint for the failed region. |
| `<ENDPOINT_TYPE>` | azureEndpoints, externalEndpoints or nestedEndpoints, as the endpoint list shows. |
| `<FAILOVER_GROUP_NAME>` | Name of the Azure SQL failover group. |
| `<REPLICA_SERVER_NAME>` | Name of the flexible server read replica in the surviving region. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<SECONDARY_SQL_SERVER_NAME>` | Azure SQL logical server that holds the secondary, which becomes the primary. |
| `<SQL_SERVER_NAME>` | Name of the Azure SQL logical server. |
| `<TRAFFIC_MANAGER_PROFILE>` | Name of the Traffic Manager profile in front of the service. |

## Steps

1. `azurerm_mssql_database` runs in `northeurope` (`azurerm_mssql_database.dr`) and `westeurope` (`azurerm_mssql_database.app`). Decide which region serves; the other is the failed side.

2. `azurerm_mssql_database.app`: *Read.* If `westeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_mssql_database.app
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

3. `azurerm_mssql_database.app`: *Read.* If this database is a geo-replica, read its links on the surviving server. A member of a failover group cannot be failed over alone: use the group's steps.

   ```sh
   az sql db replica list-links --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --query "[].{role:role,partner:partnerServer,state:replicationState}" --output table
   ```

   Expected: One line per replication link. A role that ends in Secondary means this database is the secondary.

4. `azurerm_mssql_database.app`: *Destroy.* If the primary region is down, make the secondary primary. Transactions not yet replicated are lost. With the primary up, leave out --allow-data-loss and none are.

   ```sh
   az sql db replica set-primary --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --allow-data-loss
   ```

   Expected: The command ends without an error.

5. `azurerm_mssql_database.app`: *Read.* Wait until its role reads Primary. Then send clients to this server's name.

   ```sh
   az sql db replica list-links --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --query "[].{role:role,partner:partnerServer,state:replicationState}" --output table
   ```

   Expected: One line per replication link. A role that ends in Secondary means this database is the secondary.

6. `azurerm_mssql_database.dr`: *Read.* If `northeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_mssql_database.dr
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

7. `azurerm_mssql_database.dr`: *Read.* If this database is a geo-replica, read its links on the surviving server. A member of a failover group cannot be failed over alone: use the group's steps.

   ```sh
   az sql db replica list-links --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --query "[].{role:role,partner:partnerServer,state:replicationState}" --output table
   ```

   Expected: One line per replication link. A role that ends in Secondary means this database is the secondary.

8. `azurerm_mssql_database.dr`: *Destroy.* If the primary region is down, make the secondary primary. Transactions not yet replicated are lost. With the primary up, leave out --allow-data-loss and none are.

   ```sh
   az sql db replica set-primary --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --allow-data-loss
   ```

   Expected: The command ends without an error.

9. `azurerm_mssql_database.dr`: *Read.* Wait until its role reads Primary. Then send clients to this server's name.

   ```sh
   az sql db replica list-links --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <DATABASE_NAME> --query "[].{role:role,partner:partnerServer,state:replicationState}" --output table
   ```

   Expected: One line per replication link. A role that ends in Secondary means this database is the secondary.

10. `azurerm_mysql_flexible_server` runs in `northeurope` (`azurerm_mysql_flexible_server.dr`) and `westeurope` (`azurerm_mysql_flexible_server.cms`). Decide which region serves; the other is the failed side.

11. `azurerm_mysql_flexible_server.cms`: *Read.* If `westeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_mysql_flexible_server.cms
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

12. `azurerm_mysql_flexible_server.cms`: *Destroy.* If there is a read replica and the primary region is down, stop its replication. This is one way: it becomes a standalone server. Writes not yet replicated are lost. It has no high availability until you turn it on.

    ```sh
    az mysql flexible-server replica stop-replication --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME>
    ```

    Expected: The command ends without an error after you confirm.

13. `azurerm_mysql_flexible_server.cms`: *Read.* Wait for the promotion: repeat until it reads Ready and the role is no longer Replica. Only then send clients there.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --query "{state:state,role:replicationRole}" --output yaml
    ```

    Expected: Ready, with a role other than Replica, such as None.

14. `azurerm_mysql_flexible_server.dr`: *Read.* If `northeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_mysql_flexible_server.dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

15. `azurerm_mysql_flexible_server.dr`: *Destroy.* If there is a read replica and the primary region is down, stop its replication. This is one way: it becomes a standalone server. Writes not yet replicated are lost. It has no high availability until you turn it on.

    ```sh
    az mysql flexible-server replica stop-replication --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME>
    ```

    Expected: The command ends without an error after you confirm.

16. `azurerm_mysql_flexible_server.dr`: *Read.* Wait for the promotion: repeat until it reads Ready and the role is no longer Replica. Only then send clients there.

    ```sh
    az mysql flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --query "{state:state,role:replicationRole}" --output yaml
    ```

    Expected: Ready, with a role other than Replica, such as None.

17. `azurerm_postgresql_flexible_server` runs in `northeurope` (`azurerm_postgresql_flexible_server.dr`) and `westeurope` (`azurerm_postgresql_flexible_server.orders`). Decide which region serves; the other is the failed side.

18. `azurerm_postgresql_flexible_server.dr`: *Read.* If `northeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_postgresql_flexible_server.dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

19. `azurerm_postgresql_flexible_server.dr`: *Destroy.* If there is a read replica and the primary region is down, promote it. Promotion is one way: it becomes a standalone server. Writes not yet replicated are lost. With the primary up, use --promote-option planned instead, which syncs first.

    ```sh
    az postgres flexible-server replica promote --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --promote-mode standalone --promote-option forced
    ```

    Expected: The server is returned after you confirm.

20. `azurerm_postgresql_flexible_server.dr`: *Read.* Wait for the promotion: repeat until it reads Ready and the role is no longer AsyncReplica or GeoAsyncReplica. Only then send clients there.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --query "{state:state,role:replicationRole}" --output yaml
    ```

    Expected: Ready, with a role other than AsyncReplica or GeoAsyncReplica, such as None.

21. `azurerm_postgresql_flexible_server.orders`: *Read.* If `westeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_postgresql_flexible_server.orders
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

22. `azurerm_postgresql_flexible_server.orders`: *Destroy.* If there is a read replica and the primary region is down, promote it. Promotion is one way: it becomes a standalone server. Writes not yet replicated are lost. With the primary up, use --promote-option planned instead, which syncs first.

    ```sh
    az postgres flexible-server replica promote --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --promote-mode standalone --promote-option forced
    ```

    Expected: The server is returned after you confirm.

23. `azurerm_postgresql_flexible_server.orders`: *Read.* Wait for the promotion: repeat until it reads Ready and the role is no longer AsyncReplica or GeoAsyncReplica. Only then send clients there.

    ```sh
    az postgres flexible-server show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <REPLICA_SERVER_NAME> --query "{state:state,role:replicationRole}" --output yaml
    ```

    Expected: Ready, with a role other than AsyncReplica or GeoAsyncReplica, such as None.

24. `azurerm_storage_account` runs in `northeurope` (`azurerm_storage_account.data_dr`) and `westeurope` (`azurerm_storage_account.data`). Decide which region serves; the other is the failed side.

25. `azurerm_storage_account.data`: *Read.* If `westeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_storage_account.data
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

26. `azurerm_storage_account.data_dr`: *Read.* If `northeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_storage_account.data_dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

27. `azurerm_mssql_failover_group.app`: *Read.* Read the role of the server in the surviving region. Secondary: go on. Primary: the group has already failed over.

    ```sh
    az sql failover-group show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <FAILOVER_GROUP_NAME> --query replicationRole --output tsv
    ```

    Expected: Primary or Secondary is printed: the role of this server.

28. `azurerm_mssql_failover_group.app`: *Destroy.* If the primary region is down, force the group over. Transactions not yet replicated are lost. With the primary up, leave out --allow-data-loss and none are.

    ```sh
    az sql failover-group set-primary --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <FAILOVER_GROUP_NAME> --allow-data-loss
    ```

    Expected: The command ends without an error.

29. `azurerm_mssql_failover_group.app`: *Read.* Wait until it reads Primary. The group's listener names follow it.

    ```sh
    az sql failover-group show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SECONDARY_SQL_SERVER_NAME> --name <FAILOVER_GROUP_NAME> --query replicationRole --output tsv
    ```

    Expected: Primary or Secondary is printed: the role of this server.

30. *Read.* List the endpoints and their monitor status.

    ```sh
    az network traffic-manager profile show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <TRAFFIC_MANAGER_PROFILE> --query "endpoints[].{name:name,type:type,status:endpointStatus,monitor:endpointMonitorStatus}" --output table
    ```

    Expected: Each endpoint with its status and monitor status.

31. *Destroy.* Disable the endpoint of the failed region, only when you have decided that side has failed, so Traffic Manager stops sending clients there. If a Front Door sits in front instead, take the origin out of its group.

    ```sh
    az network traffic-manager endpoint update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Disabled
    ```

    Expected: The endpoint is returned with the status Disabled.

32. *Read.* Check only the surviving endpoint is enabled and Online.

    ```sh
    az network traffic-manager profile show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <TRAFFIC_MANAGER_PROFILE> --query "endpoints[].{name:name,type:type,status:endpointStatus,monitor:endpointMonitorStatus}" --output table
    ```

    Expected: Each endpoint with its status and monitor status.

33. *Read.* Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. Fail back. Once the failed region is healthy and in sync, reverse the traffic change of the steps with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary. Azure SQL is different: the old primary rejoins as the secondary by itself.

2. `azurerm_mssql_database.app`: *Destroy.* Only when the old primary is back and has caught up as the secondary, move the primary back. No data is lost. `<SQL_SERVER_NAME>` is the old primary's server.

   ```sh
   az sql db replica set-primary --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME>
   ```

   Expected: The command ends without an error.

3. `azurerm_mssql_database.dr`: *Destroy.* Only when the old primary is back and has caught up as the secondary, move the primary back. No data is lost. `<SQL_SERVER_NAME>` is the old primary's server.

   ```sh
   az sql db replica set-primary --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <DATABASE_NAME>
   ```

   Expected: The command ends without an error.

4. `azurerm_mssql_failover_group.app`: *Destroy.* Only when the old primary is back and has caught up as the secondary, move the primary back. No data is lost. `<SQL_SERVER_NAME>` is the old primary's server.

   ```sh
   az sql failover-group set-primary --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --server <SQL_SERVER_NAME> --name <FAILOVER_GROUP_NAME>
   ```

   Expected: The command ends without an error.

5. *Change.* Re-enable the endpoint.

   ```sh
   az network traffic-manager endpoint update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Enabled
   ```

   Expected: The endpoint is returned with the status Enabled.
