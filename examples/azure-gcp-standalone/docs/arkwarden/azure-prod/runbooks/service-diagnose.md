# Diagnose a failing service

First checks, all read-only. Note what you see and when before you change anything.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.aks.azurerm_kubernetes_cluster.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None: the checks only read.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Azure: `Microsoft.ContainerService/managedClusters/listClusterUserCredential/action`, `Microsoft.ContainerService/managedClusters/read`
- Kubernetes: Get pods and list events; get pods and pods/log; list events; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AKS_CLUSTER_NAME>` | Name of the AKS cluster. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<POD_NAME>` | Name of a failing pod, from the pod list. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<SUBSCRIPTION_ID>` | Azure subscription ID or name; the model does not carry one for this resource. |

## Steps

1. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Check the cluster is running and provisioned.

   ```sh
   az aks show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME> --query "{power:powerState.code,state:provisioningState}"
   ```

   Expected: Running and Succeeded.

2. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Point kubectl at the cluster. This changes your kubeconfig only.

   ```sh
   az aks get-credentials --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME>
   ```

   Expected: The context is merged into your kubeconfig. Check it names this cluster.

3. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* List the pods and look for ones not Running or restarting often.

   ```sh
   kubectl get pods --namespace <NAMESPACE>
   ```

   Expected: The pods with READY, STATUS and RESTARTS.

4. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Read the events of the namespace.

   ```sh
   kubectl get events --namespace <NAMESPACE> --sort-by=.lastTimestamp
   ```

   Expected: The recent events, newest last. No resources found means there are none.

5. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Describe a failing pod.

   ```sh
   kubectl describe pod <POD_NAME> --namespace <NAMESPACE>
   ```

   Expected: The pod's state, its last state and its events.

6. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Read the log of its previous run.

   ```sh
   kubectl logs <POD_NAME> --namespace <NAMESPACE> --previous
   ```

   Expected: The log of the previous container. An error saying there is none means it has not restarted.
