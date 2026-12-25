# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.api.google_cloud_run_v2_service.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Scaling out adds capacity without interruption. Scaling in can end requests in progress, and some changes restart instances.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Google Cloud: `iam.serviceAccounts.actAs`, `run.services.get`, `run.services.update`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<MAX_INSTANCES>` | Maximum instances. |
| `<MIN_INSTANCES>` | Minimum instances to keep warm. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |

## Steps

1. `module.api.google_cloud_run_v2_service.this`: *Read.* Record the current scaling settings. You need them to roll back.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

2. `module.api.google_cloud_run_v2_service.this`: *Change.* Set the instance bounds. This deploys a new revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --min-instances <MIN_INSTANCES> --max-instances <MAX_INSTANCES>
   ```

   Expected: A new revision is deployed. It serves the traffic unless the service pins traffic to another revision.

3. `module.api.google_cloud_run_v2_service.this`: *Read.* Check the new revision is serving and carries the bounds.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

4. `module.api.google_cloud_run_v2_service.this`: *Read.* Terraform: plan. A diff on the scaling settings is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/gcp-prod plan -target=module.api.google_cloud_run_v2_service.this
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.api.google_cloud_run_v2_service.this`: Run the update again with the recorded values, or route traffic back to the previous revision.
