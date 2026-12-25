# Restart a service

Restart one service, check it, and know the way back. Run the diagnosis first: a restart can remove the evidence.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_cloud_run_service.worker`
- `google_cloud_run_v2_service.api`
- `google_compute_instance.x`
- `google_compute_instance_group_manager.x`
- `google_compute_region_instance_group_manager.x`
- `google_container_cluster.main`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Requests in progress can fail. A service with a single instance is down until it has restarted.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Google Cloud: `compute.instanceGroupManagers.get`, `compute.instanceGroupManagers.update`, `compute.instances.get`, `compute.instances.reset`, `compute.instances.start`, `compute.regionOperations.get`, `compute.zoneOperations.get`, `container.clusters.get`, `iam.serviceAccounts.actAs`, `run.revisions.list`, `run.services.get`, `run.services.update`
- Kubernetes: Get and patch deployments; get, list and watch deployments; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CLUSTER_NAME>` | Name of the GKE cluster. |
| `<DEPLOYMENT_NAME>` | Name of the Kubernetes deployment. |
| `<MIG_NAME>` | Name of the managed instance group. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<RESTART_LABEL>` | A new label value, such as the date and time in lower case. |
| `<REVISION_NAME>` | Name of the revision, from the revision list. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |
| `<VM_NAME>` | Name of the virtual machine. |
| `<ZONE>` | Zone of the resource, such as europe-west2-a. |

## Steps

1. `google_cloud_run_service.worker`: *Read.* List the revisions and note the one serving now.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region europe-west2 --project acme-prod-1234
   ```

   Expected: The revisions with which are active and ready.

2. `google_cloud_run_service.worker`: *Change.* Deploy a new revision by changing a label, which starts fresh instances. An image named by tag is resolved again, so it can run a newer image. The next Terraform plan may show the label: applying that deploys one more revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --update-labels restarted-at=<RESTART_LABEL>
   ```

   Expected: A new revision is deployed. It serves the traffic unless the service pins traffic to another revision.

3. `google_cloud_run_service.worker`: *Read.* Check the new revision is ready and serving. If the traffic is pinned to revisions, the new one gets none and nothing has restarted: move the traffic to it in the code.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region europe-west2 --project acme-prod-1234
   ```

   Expected: The revisions with which are active and ready.

4. `google_cloud_run_v2_service.api`: *Read.* List the revisions and note the one serving now.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region europe-west2 --project acme-prod-1234
   ```

   Expected: The revisions with which are active and ready.

5. `google_cloud_run_v2_service.api`: *Change.* Deploy a new revision by changing a label, which starts fresh instances. An image named by tag is resolved again, so it can run a newer image. The next Terraform plan may show the label: applying that deploys one more revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --update-labels restarted-at=<RESTART_LABEL>
   ```

   Expected: A new revision is deployed. It serves the traffic unless the service pins traffic to another revision.

6. `google_cloud_run_v2_service.api`: *Read.* Check the new revision is ready and serving. If the traffic is pinned to revisions, the new one gets none and nothing has restarted: move the traffic to it in the code.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region europe-west2 --project acme-prod-1234
   ```

   Expected: The revisions with which are active and ready.

7. `google_compute_instance.x`: *Read.* Check the current status.

   ```sh
   gcloud compute instances describe <VM_NAME> --zone <ZONE> --project acme-prod-1234 --format="value(status,lastStartTimestamp)"
   ```

   Expected: RUNNING and the last start time.

8. `google_compute_instance.x`: *Destroy.* Reset the instance. This is a hard power cycle: unsaved data in memory is lost.

   ```sh
   gcloud compute instances reset <VM_NAME> --zone <ZONE> --project acme-prod-1234
   ```

   Expected: The instance is updated without an error.

9. `google_compute_instance.x`: *Read.* Check it reads RUNNING. Then sign in and check that `uptime -s` is later than the reset command.

   ```sh
   gcloud compute instances describe <VM_NAME> --zone <ZONE> --project acme-prod-1234 --format="value(status,lastStartTimestamp)"
   ```

   Expected: RUNNING and the last start time.

10. `google_compute_instance_group_manager.x`: *Read.* Check the instances are healthy enough to be restarted a few at a time.

    ```sh
    gcloud compute instance-groups managed list-instances <MIG_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: Each instance with its status and current action.

11. `google_compute_instance_group_manager.x`: *Change.* Restart the instances in a rolling action.

    ```sh
    gcloud compute instance-groups managed rolling-action restart <MIG_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The group is updated without an error.

12. `google_compute_instance_group_manager.x`: *Read.* Wait until the group is stable.

    ```sh
    gcloud compute instance-groups managed wait-until <MIG_NAME> --stable --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The command ends once the group is stable.

13. `google_compute_region_instance_group_manager.x`: *Read.* Check the instances are healthy enough to be restarted a few at a time.

    ```sh
    gcloud compute instance-groups managed list-instances <MIG_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: Each instance with its status and current action.

14. `google_compute_region_instance_group_manager.x`: *Change.* Restart the instances in a rolling action.

    ```sh
    gcloud compute instance-groups managed rolling-action restart <MIG_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The group is updated without an error.

15. `google_compute_region_instance_group_manager.x`: *Read.* Wait until the group is stable.

    ```sh
    gcloud compute instance-groups managed wait-until <MIG_NAME> --stable --region europe-west2 --project acme-prod-1234
    ```

    Expected: The command ends once the group is stable.

16. `google_container_cluster.main`: *Read.* Point kubectl at the cluster.

    ```sh
    gcloud container clusters get-credentials <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234
    ```

    Expected: A kubeconfig entry is generated. Check it names this cluster.

17. `google_container_cluster.main`: *Read.* List the pods and note their state.

    ```sh
    kubectl get pods --namespace <NAMESPACE>
    ```

    Expected: The pods with READY, STATUS and RESTARTS.

18. `google_container_cluster.main`: *Change.* Restart the deployment: pods are replaced a few at a time.

    ```sh
    kubectl rollout restart deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
    ```

    Expected: The deployment is reported as restarted.

19. `google_container_cluster.main`: *Read.* Wait until the rollout finishes.

    ```sh
    kubectl rollout status deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
    ```

    Expected: "successfully rolled out" is printed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_cloud_run_service.worker`: *Change.* Send all traffic to the revision that served before.

   ```sh
   gcloud run services update-traffic <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --to-revisions <REVISION_NAME>=100
   ```

   Expected: All traffic is shown on the chosen revision.

2. `google_cloud_run_service.worker`: *Change.* Once it is fixed, send traffic to the latest revision again. This replaces any traffic split: if the code sets one, apply the code instead.

   ```sh
   gcloud run services update-traffic <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --to-latest
   ```

   Expected: All traffic is shown on the latest revision.

3. `google_cloud_run_v2_service.api`: *Change.* Send all traffic to the revision that served before.

   ```sh
   gcloud run services update-traffic <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --to-revisions <REVISION_NAME>=100
   ```

   Expected: All traffic is shown on the chosen revision.

4. `google_cloud_run_v2_service.api`: *Change.* Once it is fixed, send traffic to the latest revision again. This replaces any traffic split: if the code sets one, apply the code instead.

   ```sh
   gcloud run services update-traffic <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --to-latest
   ```

   Expected: All traffic is shown on the latest revision.

5. `google_compute_instance.x`: *Change.* A reset cannot be undone. If the instance is stopped, start it.

   ```sh
   gcloud compute instances start <VM_NAME> --zone <ZONE> --project acme-prod-1234
   ```

   Expected: The instance is started without an error.

6. `google_compute_instance_group_manager.x`: *Change.* Stop the rolling action. Instances already restarted stay restarted. This leaves the group's update type opportunistic: the next plan can show it.

   ```sh
   gcloud compute instance-groups managed rolling-action stop-proactive-update <MIG_NAME> --zone <ZONE> --project acme-prod-1234
   ```

   Expected: The group is updated without an error.

7. `google_compute_region_instance_group_manager.x`: *Change.* Stop the rolling action. Instances already restarted stay restarted. This leaves the group's update type opportunistic: the next plan can show it.

   ```sh
   gcloud compute instance-groups managed rolling-action stop-proactive-update <MIG_NAME> --region europe-west2 --project acme-prod-1234
   ```

   Expected: The group is updated without an error.

8. `google_container_cluster.main`: A restart cannot be undone, and undoing the rollout would only remove the restart mark: it brings back no older image behind the same tag, ConfigMap or Secret. If the new pods fail, read why, then correct what changed since the old pods started.
