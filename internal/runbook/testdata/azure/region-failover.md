# Fail over to another region

Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_storage_account.data`
- `azurerm_storage_account.data_dr`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: An interruption for clients until DNS answers change. Writes not yet replicated are lost, and a promotion cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Azure: `Microsoft.Network/trafficManagerProfiles/externalEndpoints/read` (or azureEndpoints or nestedEndpoints, as the endpoint is), `Microsoft.Network/trafficManagerProfiles/externalEndpoints/write` (or azureEndpoints or nestedEndpoints, as the endpoint is), `Microsoft.Network/trafficManagerProfiles/read`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ENDPOINT_NAME>` | Name of the Traffic Manager endpoint for the failed region. |
| `<ENDPOINT_TYPE>` | azureEndpoints, externalEndpoints or nestedEndpoints, as the endpoint list shows. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<TRAFFIC_MANAGER_PROFILE>` | Name of the Traffic Manager profile in front of the service. |

## Steps

1. `azurerm_storage_account` runs in `northeurope` (`azurerm_storage_account.data_dr`) and `westeurope` (`azurerm_storage_account.data`). Decide which region serves; the other is the failed side.

2. `azurerm_storage_account.data`: *Read.* If `westeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_storage_account.data
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

3. `azurerm_storage_account.data_dr`: *Read.* If `northeurope` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_storage_account.data_dr
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

4. *Read.* List the endpoints and their monitor status.

   ```sh
   az network traffic-manager profile show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <TRAFFIC_MANAGER_PROFILE> --query "endpoints[].{name:name,type:type,status:endpointStatus,monitor:endpointMonitorStatus}" --output table
   ```

   Expected: Each endpoint with its status and monitor status.

5. *Destroy.* Disable the endpoint of the failed region, only when you have decided that side has failed, so Traffic Manager stops sending clients there. If a Front Door sits in front instead, take the origin out of its group.

   ```sh
   az network traffic-manager endpoint update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Disabled
   ```

   Expected: The endpoint is returned with the status Disabled.

6. *Read.* Check only the surviving endpoint is enabled and Online.

   ```sh
   az network traffic-manager profile show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <TRAFFIC_MANAGER_PROFILE> --query "endpoints[].{name:name,type:type,status:endpointStatus,monitor:endpointMonitorStatus}" --output table
   ```

   Expected: Each endpoint with its status and monitor status.

7. *Read.* Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.

   ```sh
   terraform -chdir=envs/prod plan -detailed-exitcode
   ```

   Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. Fail back. Once the failed region is healthy and in sync, reverse the traffic change of the steps with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary.

2. *Change.* Re-enable the endpoint.

   ```sh
   az network traffic-manager endpoint update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --profile-name <TRAFFIC_MANAGER_PROFILE> --type <ENDPOINT_TYPE> --name <ENDPOINT_NAME> --endpoint-status Enabled
   ```

   Expected: The endpoint is returned with the status Enabled.
