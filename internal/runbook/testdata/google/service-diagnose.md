# Diagnose a failing service

First checks, all read-only. Note what you see and when before you change anything.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_cloud_run_service.worker`
- `google_cloud_run_v2_service.api`
- `google_cloudfunctions2_function.x`
- `google_compute_instance.x`
- `google_compute_instance_group_manager.x`
- `google_compute_region_instance_group_manager.x`
- `google_container_cluster.main`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None: the checks only read.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Google Cloud: `cloudfunctions.functions.get`, `compute.instanceGroupManagers.get`, `compute.instances.getSerialPortOutput`, `compute.instances.get`, `container.clusters.get`, `logging.logEntries.list`, `run.revisions.list`, `run.services.get`
- Kubernetes: Get pods and list events; get pods and pods/log; list events; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CLUSTER_NAME>` | Name of the GKE cluster. |
| `<FUNCTION_NAME>` | Name of the function. |
| `<MIG_NAME>` | Name of the managed instance group. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<POD_NAME>` | Name of a failing pod, from the pod list. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |
| `<VM_NAME>` | Name of the virtual machine. |
| `<ZONE>` | Zone of the resource, such as europe-west2-a. |

## Steps

1. `google_cloud_run_service.worker`: *Read.* Read the service's settings and conditions.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

2. `google_cloud_run_service.worker`: *Read.* List the revisions: a new one that never became ready is a common cause.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region europe-west2 --project acme-prod-1234
   ```

   Expected: The revisions with which are active and ready.

3. `google_cloud_run_service.worker`: *Read.* Read the errors of the last hour.

   ```sh
   gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="<SERVICE_NAME>" AND severity>=ERROR' --freshness 1h --limit 50 --project acme-prod-1234
   ```

   Expected: The error entries of the last hour. No output means there are none.

4. `google_cloud_run_v2_service.api`: *Read.* Read the service's settings and conditions.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

5. `google_cloud_run_v2_service.api`: *Read.* List the revisions: a new one that never became ready is a common cause.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region europe-west2 --project acme-prod-1234
   ```

   Expected: The revisions with which are active and ready.

6. `google_cloud_run_v2_service.api`: *Read.* Read the errors of the last hour.

   ```sh
   gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="<SERVICE_NAME>" AND severity>=ERROR' --freshness 1h --limit 50 --project acme-prod-1234
   ```

   Expected: The error entries of the last hour. No output means there are none.

7. `google_cloudfunctions2_function.x`: *Read.* Check the function's state and when it was last changed.

   ```sh
   gcloud functions describe <FUNCTION_NAME> --region europe-west2 --project acme-prod-1234 --format="value(state,updateTime)"
   ```

   Expected: ACTIVE and the last update time.

8. `google_cloudfunctions2_function.x`: *Read.* Read the last log lines.

   ```sh
   gcloud functions logs read <FUNCTION_NAME> --gen2 --region europe-west2 --project acme-prod-1234 --limit 50
   ```

   Expected: The last log lines.

9. `google_compute_instance.x`: *Read.* Check the instance status and when it last started.

   ```sh
   gcloud compute instances describe <VM_NAME> --zone <ZONE> --project acme-prod-1234 --format="value(status,lastStartTimestamp)"
   ```

   Expected: RUNNING and the last start time.

10. `google_compute_instance.x`: *Read.* Read the serial console for boot and kernel errors.

    ```sh
    gcloud compute instances get-serial-port-output <VM_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The serial console output of the instance.

11. `google_compute_instance_group_manager.x`: *Read.* Check each instance's status and current action.

    ```sh
    gcloud compute instance-groups managed list-instances <MIG_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: Each instance with its status and current action.

12. `google_compute_instance_group_manager.x`: *Read.* Read the errors of the group.

    ```sh
    gcloud compute instance-groups managed list-errors <MIG_NAME> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The errors of the group. No output means there are none.

13. `google_compute_region_instance_group_manager.x`: *Read.* Check each instance's status and current action.

    ```sh
    gcloud compute instance-groups managed list-instances <MIG_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: Each instance with its status and current action.

14. `google_compute_region_instance_group_manager.x`: *Read.* Read the errors of the group.

    ```sh
    gcloud compute instance-groups managed list-errors <MIG_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The errors of the group. No output means there are none.

15. `google_container_cluster.main`: *Read.* Check the cluster status.

    ```sh
    gcloud container clusters describe <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234 --format="value(status,currentMasterVersion)"
    ```

    Expected: RUNNING and the version.

16. `google_container_cluster.main`: *Read.* Point kubectl at the cluster. This changes your kubeconfig only.

    ```sh
    gcloud container clusters get-credentials <CLUSTER_NAME> --location europe-west2 --project acme-prod-1234
    ```

    Expected: A kubeconfig entry is generated. Check it names this cluster.

17. `google_container_cluster.main`: *Read.* List the pods and look for ones not Running or restarting often.

    ```sh
    kubectl get pods --namespace <NAMESPACE>
    ```

    Expected: The pods with READY, STATUS and RESTARTS.

18. `google_container_cluster.main`: *Read.* Read the events of the namespace.

    ```sh
    kubectl get events --namespace <NAMESPACE> --sort-by=.lastTimestamp
    ```

    Expected: The recent events, newest last. No resources found means there are none.

19. `google_container_cluster.main`: *Read.* Describe a failing pod.

    ```sh
    kubectl describe pod <POD_NAME> --namespace <NAMESPACE>
    ```

    Expected: The pod's state, its last state and its events.

20. `google_container_cluster.main`: *Read.* Read the log of its previous run.

    ```sh
    kubectl logs <POD_NAME> --namespace <NAMESPACE> --previous
    ```

    Expected: The log of the previous container. An error saying there is none means it has not restarted.
