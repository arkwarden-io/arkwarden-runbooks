# Restart a service

Restart one service, check it, and know the way back. Run the diagnosis first: a restart can remove the evidence.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.aks.azurerm_kubernetes_cluster.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Requests in progress can fail. A service with a single instance is down until it has restarted.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Azure: `Microsoft.ContainerService/managedClusters/listClusterUserCredential/action`
- Kubernetes: Get and patch deployments; get and patch deployments, and list replicasets; get, list and watch deployments; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AKS_CLUSTER_NAME>` | Name of the AKS cluster. |
| `<DEPLOYMENT_NAME>` | Name of the Kubernetes deployment. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<SUBSCRIPTION_ID>` | Azure subscription ID or name; the model does not carry one for this resource. |

## Steps

1. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Point kubectl at the cluster.

   ```sh
   az aks get-credentials --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --name <AKS_CLUSTER_NAME>
   ```

   Expected: The context is merged into your kubeconfig. Check it names this cluster.

2. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* List the pods and note their state.

   ```sh
   kubectl get pods --namespace <NAMESPACE>
   ```

   Expected: The pods with READY, STATUS and RESTARTS.

3. `module.aks.azurerm_kubernetes_cluster.this`: *Change.* Restart the deployment: pods are replaced a few at a time.

   ```sh
   kubectl rollout restart deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
   ```

   Expected: The deployment is reported as restarted.

4. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Wait until the rollout finishes.

   ```sh
   kubectl rollout status deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
   ```

   Expected: "successfully rolled out" is printed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.aks.azurerm_kubernetes_cluster.this`: *Change.* Return to the previous revision of the deployment.

   ```sh
   kubectl rollout undo deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
   ```

   Expected: The deployment is reported as rolled back.
