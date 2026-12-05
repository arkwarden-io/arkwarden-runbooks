# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `google_cloud_run_service.worker`
- `google_cloud_run_v2_service.api`
- `google_container_cluster.main`
- `google_container_node_pool.batch`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CLUSTER_NAME>` | Name of the GKE cluster. |
| `<MAX_INSTANCES>` | Maximum instances. |
| `<MAX_NODES>` | Maximum node count for the autoscaler, per zone. |
| `<MIN_INSTANCES>` | Minimum instances to keep warm. |
| `<MIN_NODES>` | Minimum node count for the autoscaler, per zone. |
| `<NODE_POOL_NAME>` | Name of the GKE node pool. |
| `<NUM_NODES>` | Number of nodes to run in the pool. On a regional cluster it is per zone. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |

## Steps

1. `google_cloud_run_service.worker`: Record the current scaling settings. You need them to roll back.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format=export
   ```

2. `google_cloud_run_service.worker`: Set the instance bounds. This deploys a new revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --min-instances <MIN_INSTANCES> --max-instances <MAX_INSTANCES>
   ```

3. `google_cloud_run_service.worker`: Check the new revision is serving and carries the bounds.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format=export
   ```

4. `google_cloud_run_service.worker`: Terraform: plan. A diff on the scaling settings is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=google_cloud_run_service.worker
   ```

5. `google_cloud_run_service.worker`: Rollback: run the update again with the recorded values, or route traffic back to the previous revision.

6. `google_cloud_run_v2_service.api`: Record the current scaling settings. You need them to roll back.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format=export
   ```

7. `google_cloud_run_v2_service.api`: Set the instance bounds. This deploys a new revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --min-instances <MIN_INSTANCES> --max-instances <MAX_INSTANCES>
   ```

8. `google_cloud_run_v2_service.api`: Check the new revision is serving and carries the bounds.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format=export
   ```

9. `google_cloud_run_v2_service.api`: Terraform: plan. A diff on the scaling settings is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=google_cloud_run_v2_service.api
   ```

10. `google_cloud_run_v2_service.api`: Rollback: run the update again with the recorded values, or route traffic back to the previous revision.

11. `google_container_cluster.main`: Record the node count and autoscaling bounds of the pool. You need them to roll back.

    ```sh
    gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
    ```

12. `google_container_cluster.main`: Resize the pool. On a regional cluster the count is per zone. This does not work on a pool the autoscaler manages.

    ```sh
    gcloud container clusters resize <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --num-nodes <NUM_NODES> --location europe-west2 --project acme-prod-1234
    ```

13. `google_container_cluster.main`: With the autoscaler on, change its bounds instead. Counts are per zone.

    ```sh
    gcloud container clusters update <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --enable-autoscaling --min-nodes <MIN_NODES> --max-nodes <MAX_NODES> --location europe-west2 --project acme-prod-1234
    ```

14. `google_container_cluster.main`: Check the pool has the new size.

    ```sh
    gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
    ```

15. `google_container_cluster.main`: Terraform: plan. A diff on the node count or autoscaling is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=google_container_cluster.main
    ```

16. `google_container_cluster.main`: Rollback: run the same command again with the recorded values.

17. `google_container_node_pool.batch`: Record the node count and autoscaling bounds of the pool. You need them to roll back.

    ```sh
    gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
    ```

18. `google_container_node_pool.batch`: Resize the pool. On a regional cluster the count is per zone. This does not work on a pool the autoscaler manages.

    ```sh
    gcloud container clusters resize <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --num-nodes <NUM_NODES> --location europe-west2 --project acme-prod-1234
    ```

19. `google_container_node_pool.batch`: With the autoscaler on, change its bounds instead. Counts are per zone.

    ```sh
    gcloud container clusters update <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --enable-autoscaling --min-nodes <MIN_NODES> --max-nodes <MAX_NODES> --location europe-west2 --project acme-prod-1234
    ```

20. `google_container_node_pool.batch`: Check the pool has the new size.

    ```sh
    gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
    ```

21. `google_container_node_pool.batch`: Terraform: plan. A diff on the node count or autoscaling is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=google_container_node_pool.batch
    ```

22. `google_container_node_pool.batch`: Rollback: run the same command again with the recorded values.
