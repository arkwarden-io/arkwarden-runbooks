# Restart a service

Restart one service, check it, and know the way back. Run the diagnosis first: a restart can remove the evidence.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_container_app.x`
- `azurerm_kubernetes_cluster.main`
- `azurerm_linux_function_app.x`
- `azurerm_linux_virtual_machine.x`
- `azurerm_linux_virtual_machine_scale_set.x`
- `azurerm_linux_web_app.x`
- `azurerm_windows_function_app.x`
- `azurerm_windows_virtual_machine.x`
- `azurerm_windows_virtual_machine_scale_set.x`
- `azurerm_windows_web_app.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Requests in progress can fail. A service with a single instance is down until it has restarted.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Azure: `Microsoft.App/containerApps/read`, `Microsoft.App/containerApps/revisions/activate/action`, `Microsoft.App/containerApps/revisions/read`, `Microsoft.App/containerApps/revisions/restart/action`, `Microsoft.Compute/virtualMachineScaleSets/restart/action`, `Microsoft.Compute/virtualMachineScaleSets/start/action`, `Microsoft.Compute/virtualMachineScaleSets/virtualMachines/read`, `Microsoft.Compute/virtualMachines/instanceView/read`, `Microsoft.Compute/virtualMachines/read`, `Microsoft.Compute/virtualMachines/restart/action`, `Microsoft.Compute/virtualMachines/start/action`, `Microsoft.ContainerService/managedClusters/listClusterUserCredential/action`, `Microsoft.Web/sites/config/read`, `Microsoft.Web/sites/publishxml/action`, `Microsoft.Web/sites/read`, `Microsoft.Web/sites/restart/action`, `Microsoft.Web/sites/start/action`
- Kubernetes: Get and patch deployments; get, list and watch deployments; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AKS_CLUSTER_NAME>` | Name of the AKS cluster. |
| `<CONTAINER_APP_NAME>` | Name of the container app. |
| `<DEPLOYMENT_NAME>` | Name of the Kubernetes deployment. |
| `<FUNCTION_APP_NAME>` | Name of the function app. |
| `<INSTANCE_ID>` | ID of the virtual machine instance. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<REVISION_NAME>` | Name of the revision, from the revision list. |
| `<VMSS_NAME>` | Name of the virtual machine scale set. |
| `<VM_NAME>` | Name of the virtual machine. |
| `<WEBAPP_NAME>` | Name of the App Service app the certificate is bound to. |

## Steps

1. `azurerm_container_app.x`: *Read.* List the revisions, inactive ones included, and note the active one.

   ```sh
   az containerapp revision list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --all --output table
   ```

   Expected: The revisions with whether each is active, its replicas and its health.

2. `azurerm_container_app.x`: *Change.* Restart the active revision.

   ```sh
   az containerapp revision restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --revision <REVISION_NAME>
   ```

   Expected: The command reports that the restart succeeded.

3. `azurerm_container_app.x`: *Read.* Check it is running and healthy.

   ```sh
   az containerapp revision list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --all --output table
   ```

   Expected: The revisions with whether each is active, its replicas and its health.

4. `azurerm_kubernetes_cluster.main`: *Read.* Point kubectl at the cluster.

   ```sh
   az aks get-credentials --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME>
   ```

   Expected: The context is merged into your kubeconfig. Check it names this cluster.

5. `azurerm_kubernetes_cluster.main`: *Read.* List the pods and note their state.

   ```sh
   kubectl get pods --namespace <NAMESPACE>
   ```

   Expected: The pods with READY, STATUS and RESTARTS.

6. `azurerm_kubernetes_cluster.main`: *Change.* Restart the deployment: pods are replaced a few at a time.

   ```sh
   kubectl rollout restart deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
   ```

   Expected: The deployment is reported as restarted.

7. `azurerm_kubernetes_cluster.main`: *Read.* Wait until the rollout finishes.

   ```sh
   kubectl rollout status deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
   ```

   Expected: "successfully rolled out" is printed.

8. `azurerm_linux_function_app.x`: *Read.* Check the current state.

   ```sh
   az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
   ```

   Expected: Running, Normal and the host name.

9. `azurerm_linux_function_app.x`: *Change.* Restart the function app.

   ```sh
   az functionapp restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME>
   ```

   Expected: The command returns with no output.

10. `azurerm_linux_function_app.x`: *Read.* Check it reads Running.

    ```sh
    az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

11. `azurerm_linux_virtual_machine.x`: *Read.* Check the current state.

    ```sh
    az vm get-instance-view --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "instanceView.statuses[].displayStatus"
    ```

    Expected: Provisioning succeeded and VM running.

12. `azurerm_linux_virtual_machine.x`: *Change.* Restart the virtual machine.

    ```sh
    az vm restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME>
    ```

    Expected: The command ends without an error.

13. `azurerm_linux_virtual_machine.x`: *Read.* Check it reads running.

    ```sh
    az vm get-instance-view --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "instanceView.statuses[].displayStatus"
    ```

    Expected: Provisioning succeeded and VM running.

14. `azurerm_linux_virtual_machine_scale_set.x`: *Read.* List the instances and pick one. Restart one at a time.

    ```sh
    az vmss list-instances --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --output table
    ```

    Expected: Each instance with its provisioning state.

15. `azurerm_linux_virtual_machine_scale_set.x`: *Change.* Restart it.

    ```sh
    az vmss restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --instance-ids <INSTANCE_ID>
    ```

    Expected: The command ends without an error.

16. `azurerm_linux_virtual_machine_scale_set.x`: *Read.* Check it has succeeded and passes its health check before the next one.

    ```sh
    az vmss list-instances --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --output table
    ```

    Expected: Each instance with its provisioning state.

17. `azurerm_linux_web_app.x`: *Read.* Check the current state.

    ```sh
    az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

18. `azurerm_linux_web_app.x`: *Change.* Restart the app. Requests can fail while it starts.

    ```sh
    az webapp restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>
    ```

    Expected: The command returns with no output.

19. `azurerm_linux_web_app.x`: *Read.* Check it reads Running, then call it.

    ```sh
    az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

20. `azurerm_windows_function_app.x`: *Read.* Check the current state.

    ```sh
    az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

21. `azurerm_windows_function_app.x`: *Change.* Restart the function app.

    ```sh
    az functionapp restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME>
    ```

    Expected: The command returns with no output.

22. `azurerm_windows_function_app.x`: *Read.* Check it reads Running.

    ```sh
    az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

23. `azurerm_windows_virtual_machine.x`: *Read.* Check the current state.

    ```sh
    az vm get-instance-view --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "instanceView.statuses[].displayStatus"
    ```

    Expected: Provisioning succeeded and VM running.

24. `azurerm_windows_virtual_machine.x`: *Change.* Restart the virtual machine.

    ```sh
    az vm restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME>
    ```

    Expected: The command ends without an error.

25. `azurerm_windows_virtual_machine.x`: *Read.* Check it reads running.

    ```sh
    az vm get-instance-view --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "instanceView.statuses[].displayStatus"
    ```

    Expected: Provisioning succeeded and VM running.

26. `azurerm_windows_virtual_machine_scale_set.x`: *Read.* List the instances and pick one. Restart one at a time.

    ```sh
    az vmss list-instances --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --output table
    ```

    Expected: Each instance with its provisioning state.

27. `azurerm_windows_virtual_machine_scale_set.x`: *Change.* Restart it.

    ```sh
    az vmss restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --instance-ids <INSTANCE_ID>
    ```

    Expected: The command ends without an error.

28. `azurerm_windows_virtual_machine_scale_set.x`: *Read.* Check it has succeeded and passes its health check before the next one.

    ```sh
    az vmss list-instances --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --output table
    ```

    Expected: Each instance with its provisioning state.

29. `azurerm_windows_web_app.x`: *Read.* Check the current state.

    ```sh
    az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

30. `azurerm_windows_web_app.x`: *Change.* Restart the app. Requests can fail while it starts.

    ```sh
    az webapp restart --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>
    ```

    Expected: The command returns with no output.

31. `azurerm_windows_web_app.x`: *Read.* Check it reads Running, then call it.

    ```sh
    az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_container_app.x`: *Change.* Activate the revision that was healthy before. This needs multiple revision mode, and it moves no traffic: set the traffic weight to that revision in the code.

   ```sh
   az containerapp revision activate --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --revision <REVISION_NAME>
   ```

   Expected: The command reports that the activation succeeded.

2. `azurerm_kubernetes_cluster.main`: A restart cannot be undone, and undoing the rollout would only remove the restart mark: it brings back no older image behind the same tag, ConfigMap or Secret. If the new pods fail, read why, then correct what changed since the old pods started.

3. `azurerm_linux_function_app.x`: *Change.* A restart cannot be undone. If the app stays stopped, start it.

   ```sh
   az functionapp start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME>
   ```

   Expected: The command ends without an error.

4. `azurerm_linux_virtual_machine.x`: *Change.* A restart cannot be undone. If the machine is stopped, start it.

   ```sh
   az vm start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME>
   ```

   Expected: The command ends without an error.

5. `azurerm_linux_virtual_machine_scale_set.x`: *Change.* A restart cannot be undone. If the instance is stopped, start it.

   ```sh
   az vmss start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --instance-ids <INSTANCE_ID>
   ```

   Expected: The command ends without an error.

6. `azurerm_linux_web_app.x`: *Change.* A restart cannot be undone. If the app stays stopped, start it.

   ```sh
   az webapp start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>
   ```

   Expected: The command returns with no output.

7. `azurerm_windows_function_app.x`: *Change.* A restart cannot be undone. If the app stays stopped, start it.

   ```sh
   az functionapp start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME>
   ```

   Expected: The command ends without an error.

8. `azurerm_windows_virtual_machine.x`: *Change.* A restart cannot be undone. If the machine is stopped, start it.

   ```sh
   az vm start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME>
   ```

   Expected: The command ends without an error.

9. `azurerm_windows_virtual_machine_scale_set.x`: *Change.* A restart cannot be undone. If the instance is stopped, start it.

   ```sh
   az vmss start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --instance-ids <INSTANCE_ID>
   ```

   Expected: The command ends without an error.

10. `azurerm_windows_web_app.x`: *Change.* A restart cannot be undone. If the app stays stopped, start it.

    ```sh
    az webapp start --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>
    ```

    Expected: The command returns with no output.
