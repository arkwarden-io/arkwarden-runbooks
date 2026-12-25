# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_kubernetes_cluster.main`
- `azurerm_kubernetes_cluster_node_pool.batch`
- `azurerm_service_plan.web`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Scaling out adds capacity without interruption. Scaling in can end requests in progress, and some changes restart instances.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Azure: `Microsoft.ContainerService/managedClusters/agentPools/read`, `Microsoft.ContainerService/managedClusters/agentPools/write`, `Microsoft.Web/serverfarms/read`, `Microsoft.Web/serverfarms/write`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<AKS_CLUSTER_NAME>` | Name of the AKS cluster. |
| `<APP_SERVICE_PLAN_NAME>` | Name of the App Service plan. |
| `<MAX_COUNT>` | Maximum node count for the autoscaler. |
| `<MIN_COUNT>` | Minimum node count for the autoscaler. |
| `<NODEPOOL_NAME>` | Name of the node pool. |
| `<NODE_COUNT>` | Number of nodes to run. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<WORKER_COUNT>` | Number of workers (instances) for the plan. |

## Steps

1. `azurerm_kubernetes_cluster.main`: *Read.* Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

2. `azurerm_kubernetes_cluster.main`: *Change.* Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

   Expected: The pool is returned with the new count.

3. `azurerm_kubernetes_cluster.main`: *Change.* With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

   Expected: The pool is returned with the new bounds.

4. `azurerm_kubernetes_cluster.main`: *Read.* Check the pool has the new count.

   ```sh
   az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

5. `azurerm_kubernetes_cluster.main`: *Read.* Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_kubernetes_cluster.main
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

6. `azurerm_kubernetes_cluster_node_pool.batch`: *Read.* Record the node count, bounds and whether the autoscaler is on. You need them to roll back.

   ```sh
   az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

7. `azurerm_kubernetes_cluster_node_pool.batch`: *Change.* Set the node count. This fails while the autoscaler is on.

   ```sh
   az aks nodepool scale --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --node-count <NODE_COUNT>
   ```

   Expected: The pool is returned with the new count.

8. `azurerm_kubernetes_cluster_node_pool.batch`: *Change.* With the autoscaler on, change its bounds instead.

   ```sh
   az aks nodepool update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --update-cluster-autoscaler --min-count <MIN_COUNT> --max-count <MAX_COUNT>
   ```

   Expected: The pool is returned with the new bounds.

9. `azurerm_kubernetes_cluster_node_pool.batch`: *Read.* Check the pool has the new count.

   ```sh
   az aks nodepool show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --cluster-name <AKS_CLUSTER_NAME> --name <NODEPOOL_NAME> --query "{count:count,min:minCount,max:maxCount,autoscaler:enableAutoScaling}"
   ```

   Expected: The node count, bounds and autoscaler setting are shown.

10. `azurerm_kubernetes_cluster_node_pool.batch`: *Read.* Terraform: plan. A diff on the node count or bounds is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_kubernetes_cluster_node_pool.batch
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

11. `azurerm_service_plan.web`: *Read.* Record the SKU and worker count. You need them to roll back.

    ```sh
    az appservice plan show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --query "{sku:sku.name,workers:sku.capacity}"
    ```

    Expected: The SKU and worker count are shown.

12. `azurerm_service_plan.web`: *Change.* Set the number of workers. Changing the SKU needs a different command and may restart apps.

    ```sh
    az appservice plan update --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --number-of-workers <WORKER_COUNT>
    ```

    Expected: The plan is returned with the new worker count.

13. `azurerm_service_plan.web`: *Read.* Check the plan has the new worker count.

    ```sh
    az appservice plan show --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <APP_SERVICE_PLAN_NAME> --query "{sku:sku.name,workers:sku.capacity}"
    ```

    Expected: The SKU and worker count are shown.

14. `azurerm_service_plan.web`: *Read.* Terraform: plan. A diff on the SKU capacity is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_service_plan.web
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_kubernetes_cluster.main`: Run the same command again with the recorded values.

2. `azurerm_kubernetes_cluster_node_pool.batch`: Run the same command again with the recorded values.

3. `azurerm_service_plan.web`: Run the update again with the recorded worker count.
