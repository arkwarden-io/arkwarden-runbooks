# Diagnose a failing service

First checks, all read-only. Note what you see and when before you change anything.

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
- Service impact: None: the checks only read.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Azure: `Microsoft.App/containerApps/getAuthToken/action`, `Microsoft.App/containerApps/read`, `Microsoft.App/containerApps/revisions/read`, `Microsoft.App/containerApps/revisions/replicas/read`, `Microsoft.Compute/virtualMachineScaleSets/virtualMachines/read`, `Microsoft.Compute/virtualMachines/instanceView/read`, `Microsoft.Compute/virtualMachines/read`, `Microsoft.Compute/virtualMachines/retrieveBootDiagnosticsData/action`, `Microsoft.ContainerService/managedClusters/listClusterUserCredential/action`, `Microsoft.ContainerService/managedClusters/read`, `Microsoft.Insights/eventtypes/values/read`, `Microsoft.Web/sites/basicPublishingCredentialsPolicies/read`, `Microsoft.Web/sites/config/list/action`, `Microsoft.Web/sites/config/read`, `Microsoft.Web/sites/publishxml/action`, `Microsoft.Web/sites/read`
- Kubernetes: Get pods and list events; get pods and pods/log; list events; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AKS_CLUSTER_NAME>` | Name of the AKS cluster. |
| `<CONTAINER_APP_NAME>` | Name of the container app. |
| `<FUNCTION_APP_NAME>` | Name of the function app. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<POD_NAME>` | Name of a failing pod, from the pod list. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<VMSS_NAME>` | Name of the virtual machine scale set. |
| `<VM_NAME>` | Name of the virtual machine. |
| `<WEBAPP_NAME>` | Name of the App Service app the certificate is bound to. |

## Steps

1. `azurerm_container_app.x`: *Read.* Check the revisions: which is active, how many replicas, and its health.

   ```sh
   az containerapp revision list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --all --output table
   ```

   Expected: The revisions with whether each is active, its replicas and its health.

2. `azurerm_container_app.x`: *Read.* Read the last log lines.

   ```sh
   az containerapp logs show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <CONTAINER_APP_NAME> --tail 100
   ```

   Expected: The last log lines.

3. `azurerm_container_app.x`: *Read.* Read what changed in the resource group in the last day.

   ```sh
   az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
   ```

   Expected: The operations of the last day with their status and caller.

4. `azurerm_kubernetes_cluster.main`: *Read.* Check the cluster is running and provisioned.

   ```sh
   az aks show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME> --query "{power:powerState.code,state:provisioningState}"
   ```

   Expected: Running and Succeeded.

5. `azurerm_kubernetes_cluster.main`: *Read.* Point kubectl at the cluster. This changes your kubeconfig only.

   ```sh
   az aks get-credentials --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME>
   ```

   Expected: The context is merged into your kubeconfig. Check it names this cluster.

6. `azurerm_kubernetes_cluster.main`: *Read.* List the pods and look for ones not Running or restarting often.

   ```sh
   kubectl get pods --namespace <NAMESPACE>
   ```

   Expected: The pods with READY, STATUS and RESTARTS.

7. `azurerm_kubernetes_cluster.main`: *Read.* Read the events of the namespace.

   ```sh
   kubectl get events --namespace <NAMESPACE> --sort-by=.lastTimestamp
   ```

   Expected: The recent events, newest last. No resources found means there are none.

8. `azurerm_kubernetes_cluster.main`: *Read.* Describe a failing pod.

   ```sh
   kubectl describe pod <POD_NAME> --namespace <NAMESPACE>
   ```

   Expected: The pod's state, its last state and its events.

9. `azurerm_kubernetes_cluster.main`: *Read.* Read the log of its previous run.

   ```sh
   kubectl logs <POD_NAME> --namespace <NAMESPACE> --previous
   ```

   Expected: The log of the previous container. An error saying there is none means it has not restarted.

10. `azurerm_linux_function_app.x`: *Read.* Check the function app's state and availability.

    ```sh
    az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

11. `azurerm_linux_function_app.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

12. `azurerm_linux_virtual_machine.x`: *Read.* Check the power and provisioning state.

    ```sh
    az vm get-instance-view --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "instanceView.statuses[].displayStatus"
    ```

    Expected: Provisioning succeeded and VM running.

13. `azurerm_linux_virtual_machine.x`: *Read.* Read the boot log. Boot diagnostics must be on.

    ```sh
    az vm boot-diagnostics get-boot-log --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME>
    ```

    Expected: The boot log of the machine.

14. `azurerm_linux_virtual_machine.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

15. `azurerm_linux_virtual_machine_scale_set.x`: *Read.* Check each instance's provisioning state.

    ```sh
    az vmss list-instances --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --output table
    ```

    Expected: Each instance with its provisioning state.

16. `azurerm_linux_virtual_machine_scale_set.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

17. `azurerm_linux_web_app.x`: *Read.* Check the app's state and availability.

    ```sh
    az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

18. `azurerm_linux_web_app.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

19. `azurerm_linux_web_app.x`: *Read.* Follow the log. It shows lines only when application logging is on. Stop with Ctrl+C.

    ```sh
    az webapp log tail --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>
    ```

    Expected: Log lines as they arrive.

20. `azurerm_windows_function_app.x`: *Read.* Check the function app's state and availability.

    ```sh
    az functionapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <FUNCTION_APP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

21. `azurerm_windows_function_app.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

22. `azurerm_windows_virtual_machine.x`: *Read.* Check the power and provisioning state.

    ```sh
    az vm get-instance-view --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME> --query "instanceView.statuses[].displayStatus"
    ```

    Expected: Provisioning succeeded and VM running.

23. `azurerm_windows_virtual_machine.x`: *Read.* Read the boot log. Boot diagnostics must be on.

    ```sh
    az vm boot-diagnostics get-boot-log --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VM_NAME>
    ```

    Expected: The boot log of the machine.

24. `azurerm_windows_virtual_machine.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

25. `azurerm_windows_virtual_machine_scale_set.x`: *Read.* Check each instance's provisioning state.

    ```sh
    az vmss list-instances --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <VMSS_NAME> --output table
    ```

    Expected: Each instance with its provisioning state.

26. `azurerm_windows_virtual_machine_scale_set.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

27. `azurerm_windows_web_app.x`: *Read.* Check the app's state and availability.

    ```sh
    az webapp show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --query "{state:state,availability:availabilityState,host:defaultHostName}"
    ```

    Expected: Running, Normal and the host name.

28. `azurerm_windows_web_app.x`: *Read.* Read what changed in the resource group in the last day.

    ```sh
    az monitor activity-log list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --offset 1d --query "[].{time:eventTimestamp,operation:operationName.value,status:status.value,caller:caller}" --output table
    ```

    Expected: The operations of the last day with their status and caller.

29. `azurerm_windows_web_app.x`: *Read.* Follow the log. It shows lines only when application logging is on. Stop with Ctrl+C.

    ```sh
    az webapp log tail --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME>
    ```

    Expected: Log lines as they arrive.
