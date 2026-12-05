# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `azurerm_kubernetes_cluster.main`
- `azurerm_kubernetes_cluster_node_pool.batch`
- `azurerm_service_plan.web`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AKS_CLUSTER_NAME>` | Name of the AKS cluster. |
| `<APP_SERVICE_PLAN_NAME>` | Name of the App Service plan. |
| `<MAX_COUNT>` | Maximum node count for the autoscaler. |
| `<MIN_COUNT>` | Minimum node count for the autoscaler. |
| `<NODEPOOL_NAME>` | Name of the node pool. |
| `<NODE_COUNT>` | Number of nodes to run. On a regional GKE cluster it is per zone. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<WORKER_COUNT>` | Number of workers (instances) for the plan. |

## Steps

1. `azurerm_kubernetes_cluster.main`: Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

2. `azurerm_kubernetes_cluster.main`: Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

3. `azurerm_kubernetes_cluster.main`: With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

4. `azurerm_kubernetes_cluster.main`: Check the pool has the new count.

   ```sh
   az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

5. `azurerm_kubernetes_cluster.main`: Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_kubernetes_cluster.main
   ```

6. `azurerm_kubernetes_cluster.main`: Rollback: run the same command again with the recorded values.

7. `azurerm_kubernetes_cluster_node_pool.batch`: Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

8. `azurerm_kubernetes_cluster_node_pool.batch`: Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

9. `azurerm_kubernetes_cluster_node_pool.batch`: With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

10. `azurerm_kubernetes_cluster_node_pool.batch`: Check the pool has the new count.

    ```sh
    az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
    ```

11. `azurerm_kubernetes_cluster_node_pool.batch`: Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_kubernetes_cluster_node_pool.batch
    ```

12. `azurerm_kubernetes_cluster_node_pool.batch`: Rollback: run the same command again with the recorded values.

13. `azurerm_service_plan.web`: Record the SKU and worker count. You need them to roll back.

    ```sh
    az appservice plan show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --query "{sku:sku.name,workers:sku.capacity}"
    ```

14. `azurerm_service_plan.web`: Set the number of workers. Changing the SKU needs a different command and may restart apps.

    ```sh
    az appservice plan update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --number-of-workers <WORKER_COUNT>
    ```

15. `azurerm_service_plan.web`: Check the plan has the new worker count.

    ```sh
    az appservice plan show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --query "{sku:sku.name,workers:sku.capacity}"
    ```

16. `azurerm_service_plan.web`: Terraform: plan. A diff on the SKU capacity is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_service_plan.web
    ```

17. `azurerm_service_plan.web`: Rollback: run the update again with the recorded worker count.
