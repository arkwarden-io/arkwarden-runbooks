# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.aks.azurerm_kubernetes_cluster.this`
- `module.aks.azurerm_kubernetes_cluster_node_pool.workload`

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

1. `module.aks.azurerm_kubernetes_cluster.this`: Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

2. `module.aks.azurerm_kubernetes_cluster.this`: Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

3. `module.aks.azurerm_kubernetes_cluster.this`: With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

4. `module.aks.azurerm_kubernetes_cluster.this`: Check the pool has the new count.

   ```sh
   az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

5. `module.aks.azurerm_kubernetes_cluster.this`: Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/azure-prod plan -target=module.aks.azurerm_kubernetes_cluster.this
   ```

6. `module.aks.azurerm_kubernetes_cluster.this`: Rollback: run the same command again with the recorded values.

7. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

8. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

9. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

10. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: Check the pool has the new count.

    ```sh
    az aks nodepool show --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
    ```

11. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/azure-prod plan -target=module.aks.azurerm_kubernetes_cluster_node_pool.workload
    ```

12. `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: Rollback: run the same command again with the recorded values.
