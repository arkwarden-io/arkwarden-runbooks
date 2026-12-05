# Fail over to another region

Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `azurerm_storage_account.data`
- `azurerm_storage_account.data_dr`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ENDPOINT_NAME>` | Name of the Traffic Manager endpoint for the failed region. |
| `<ENDPOINT_TYPE>` | azureEndpoints, externalEndpoints or nestedEndpoints, as the endpoint list shows. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<TRAFFIC_MANAGER_PROFILE>` | Name of the Traffic Manager profile in front of the service. |

## Steps

1. `azurerm_storage_account` runs in `northeurope` (`azurerm_storage_account.data_dr`) and `westeurope` (`azurerm_storage_account.data`). Decide which region serves; the other is the failed side.

2. `azurerm_storage_account.data`: If `westeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_storage_account.data
   ```

3. `azurerm_storage_account.data_dr`: If `northeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_storage_account.data_dr
   ```

4. List the endpoints and their monitor status.

   ```sh
   az network traffic-manager profile show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <TRAFFIC_MANAGER_PROFILE> --query "endpoints[].{name:name,type:type,status:endpointStatus,monitor:endpointMonitorStatus}" --output table
   ```

5. Disable the endpoint of the failed region so Traffic Manager stops sending clients there. If a Front Door sits in front instead, take the origin out of its group.

   ```sh
   az network traffic-manager endpoint update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Disabled
   ```

6. Check only the surviving endpoint is enabled and Online.

   ```sh
   az network traffic-manager profile show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <TRAFFIC_MANAGER_PROFILE> --query "endpoints[].{name:name,type:type,status:endpointStatus,monitor:endpointMonitorStatus}" --output table
   ```

7. Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.

   ```sh
   terraform -chdir=envs/prod plan -detailed-exitcode
   ```

8. Rollback (fail back): once the failed region is healthy and in sync, reverse the traffic change above with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary.

9. Rollback: re-enable the endpoint.

   ```sh
   az network traffic-manager endpoint update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Enabled
   ```
