# Restart a service

Restart one service, check it, and know the way back. Run the diagnosis first: a restart can remove the evidence.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.api.google_cloud_run_v2_service.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Requests in progress can fail. A service with a single instance is down until it has restarted.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Google Cloud: `iam.serviceAccounts.actAs`, `run.revisions.list`, `run.services.get`, `run.services.update`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<RESTART_LABEL>` | A new label value, such as the date and time in lower case. |
| `<REVISION_NAME>` | Name of the revision, from the revision list. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |

## Steps

1. `module.api.google_cloud_run_v2_service.this`: *Read.* List the revisions and note the one serving now.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region <REGION> --project <PROJECT_ID>
   ```

   Expected: The revisions with which are active and ready.

2. `module.api.google_cloud_run_v2_service.this`: *Change.* Deploy a new revision by changing a label, which starts fresh instances. An image named by tag is resolved again, so it can run a newer image. The next Terraform plan may show the label: applying that deploys one more revision.

   ```sh
   gcloud run services update <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --update-labels restarted-at=<RESTART_LABEL>
   ```

   Expected: A new revision is deployed. It serves the traffic unless the service pins traffic to another revision.

3. `module.api.google_cloud_run_v2_service.this`: *Read.* Check the new revision is ready and serving. If the traffic is pinned to revisions, the new one gets none and nothing has restarted: move the traffic to it in the code.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region <REGION> --project <PROJECT_ID>
   ```

   Expected: The revisions with which are active and ready.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.api.google_cloud_run_v2_service.this`: *Change.* Send all traffic to the revision that served before.

   ```sh
   gcloud run services update-traffic <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --to-revisions <REVISION_NAME>=100
   ```

   Expected: All traffic is shown on the chosen revision.

2. `module.api.google_cloud_run_v2_service.this`: *Change.* Once it is fixed, send traffic to the latest revision again. This replaces any traffic split: if the code sets one, apply the code instead.

   ```sh
   gcloud run services update-traffic <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --to-latest
   ```

   Expected: All traffic is shown on the latest revision.
