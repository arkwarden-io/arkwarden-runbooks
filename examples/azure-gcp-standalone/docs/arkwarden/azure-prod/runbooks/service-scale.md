# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.aks.azurerm_kubernetes_cluster.this`
- `module.aks.azurerm_kubernetes_cluster_node_pool.workload`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Scaling out adds capacity without interruption. Scaling in can end requests in progress, and some changes restart instances.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Azure: `Microsoft.ContainerService/managedClusters/agentPools/read`, `Microsoft.ContainerService/managedClusters/agentPools/write`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AKS_CLUSTER_NAME>` | Name of the AKS cluster. |
| `<MAX_COUNT>` | Maximum node count for the autoscaler. |
| `<MIN_COUNT>` | Minimum node count for the autoscaler. |
| `<NODEPOOL_NAME>` | Name of the node pool. |
| `<NODE_COUNT>` | Number of nodes to run. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<SUBSCRIPTION_ID>` | Azure subscription ID or name; the model does not carry one for this resource. |

## Steps

1. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

2. `module.aks.azurerm_kubernetes_cluster.this`: *Change.* Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

   Expected: The pool is returned with the new count.

3. `module.aks.azurerm_kubernetes_cluster.this`: *Change.* With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

   Expected: The pool is returned with the new bounds.

4. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Check the pool has the new count.

   ```sh
   az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

5. `module.aks.azurerm_kubernetes_cluster.this`: *Read.* Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/azure-prod plan -target=module.aks.azurerm_kubernetes_cluster.this
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

6. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: *Read.* Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

7. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: *Change.* Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

   Expected: The pool is returned with the new count.

8. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: *Change.* With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

   Expected: The pool is returned with the new bounds.

9. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: *Read.* Check the pool has the new count.

   ```sh
   az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

10. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: *Read.* Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/azure-prod plan -target=module.aks.azurerm_kubernetes_cluster_node_pool.workload
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.aks.azurerm_kubernetes_cluster.this`: Run the same command again with the recorded values.

2. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: Run the same command again with the recorded values.
