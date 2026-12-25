# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_cloud_run_service.worker`
- `google_cloud_run_v2_service.api`
- `google_container_cluster.main`
- `google_container_node_pool.batch`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Scaling out adds capacity without interruption. Scaling in can end requests in progress, and some changes restart instances.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Google Cloud: `container.clusters.get`, `container.clusters.update`, `container.operations.get`, `iam.serviceAccounts.actAs`, `run.services.get`, `run.services.update`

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

1. `google_cloud_run_service.worker`: *Read.* Record the current scaling settings. You need them to roll back.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

2. `google_cloud_run_service.worker`: *Change.* Set the instance bounds. This deploys a new revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --min-instances <MIN_INSTANCES> --max-instances <MAX_INSTANCES>
   ```

   Expected: A new revision is deployed. It serves the traffic unless the service pins traffic to another revision.

3. `google_cloud_run_service.worker`: *Read.* Check the new revision is serving and carries the bounds.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

4. `google_cloud_run_service.worker`: *Read.* Terraform: plan. A diff on the scaling settings is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=google_cloud_run_service.worker
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

5. `google_cloud_run_v2_service.api`: *Read.* Record the current scaling settings. You need them to roll back.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

6. `google_cloud_run_v2_service.api`: *Change.* Set the instance bounds. This deploys a new revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --min-instances <MIN_INSTANCES> --max-instances <MAX_INSTANCES>
   ```

   Expected: A new revision is deployed. It serves the traffic unless the service pins traffic to another revision.

7. `google_cloud_run_v2_service.api`: *Read.* Check the new revision is serving and carries the bounds.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

8. `google_cloud_run_v2_service.api`: *Read.* Terraform: plan. A diff on the scaling settings is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=google_cloud_run_v2_service.api
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

9. `google_container_cluster.main`: *Read.* Record the node count and autoscaling bounds of the pool. You need them to roll back.

   ```sh
   gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
   ```

   Expected: The pool's initial node count, which is not the number of nodes now, and its autoscaling bounds are shown.

10. `google_container_cluster.main`: *Change.* Resize the pool. On a regional cluster the count is per zone. This does not work on a pool the autoscaler manages.

    ```sh
    gcloud container clusters resize <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --num-nodes <NUM_NODES> --location europe-west2 --project acme-prod-1234
    ```

    Expected: The pool is resized without an error, after you confirm.

11. `google_container_cluster.main`: *Change.* With the autoscaler on, change its bounds instead. Counts are per zone.

    ```sh
    gcloud container clusters update <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --enable-autoscaling --min-nodes <MIN_NODES> --max-nodes <MAX_NODES> --location europe-west2 --project acme-prod-1234
    ```

    Expected: The cluster is updated without an error.

12. `google_container_cluster.main`: *Read.* Check the pool has the new size.

    ```sh
    gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
    ```

    Expected: The pool's initial node count, which is not the number of nodes now, and its autoscaling bounds are shown.

13. `google_container_cluster.main`: *Read.* Terraform: plan. A diff on the node count or autoscaling is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=google_container_cluster.main
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

14. `google_container_node_pool.batch`: *Read.* Record the node count and autoscaling bounds of the pool. You need them to roll back.

    ```sh
    gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
    ```

    Expected: The pool's initial node count, which is not the number of nodes now, and its autoscaling bounds are shown.

15. `google_container_node_pool.batch`: *Change.* Resize the pool. On a regional cluster the count is per zone. This does not work on a pool the autoscaler manages.

    ```sh
    gcloud container clusters resize <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --num-nodes <NUM_NODES> --location europe-west2 --project acme-prod-1234
    ```

    Expected: The pool is resized without an error, after you confirm.

16. `google_container_node_pool.batch`: *Change.* With the autoscaler on, change its bounds instead. Counts are per zone.

    ```sh
    gcloud container clusters update <CLUSTER_NAME> --node-pool <NODE_POOL_NAME> --enable-autoscaling --min-nodes <MIN_NODES> --max-nodes <MAX_NODES> --location europe-west2 --project acme-prod-1234
    ```

    Expected: The cluster is updated without an error.

17. `google_container_node_pool.batch`: *Read.* Check the pool has the new size.

    ```sh
    gcloud container node-pools describe <NODE_POOL_NAME> --cluster <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="yaml(initialNodeCount,autoscaling)"
    ```

    Expected: The pool's initial node count, which is not the number of nodes now, and its autoscaling bounds are shown.

18. `google_container_node_pool.batch`: *Read.* Terraform: plan. A diff on the node count or autoscaling is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=google_container_node_pool.batch
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_cloud_run_service.worker`: Run the update again with the recorded values, or route traffic back to the previous revision.

2. `google_cloud_run_v2_service.api`: Run the update again with the recorded values, or route traffic back to the previous revision.

3. `google_container_cluster.main`: Run the same command again with the recorded values.

4. `google_container_node_pool.batch`: Run the same command again with the recorded values.
