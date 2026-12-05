# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.api.google_cloud_run_v2_service.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<MAX_INSTANCES>` | Maximum instances. |
| `<MIN_INSTANCES>` | Minimum instances to keep warm. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |

## Steps

1. `module.api.google_cloud_run_v2_service.this`: Record the current scaling settings. You need them to roll back.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --format=export
   ```

2. `module.api.google_cloud_run_v2_service.this`: Set the instance bounds. This deploys a new revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --min-instances <MIN_INSTANCES> --max-instances <MAX_INSTANCES>
   ```

3. `module.api.google_cloud_run_v2_service.this`: Check the new revision is serving and carries the bounds.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --format=export
   ```

4. `module.api.google_cloud_run_v2_service.this`: Terraform: plan. A diff on the scaling settings is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/gcp-prod plan -target=module.api.google_cloud_run_v2_service.this
   ```

5. `module.api.google_cloud_run_v2_service.this`: Rollback: run the update again with the recorded values, or route traffic back to the previous revision.
