# Diagnose a failing service

First checks, all read-only. Note what you see and when before you change anything.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.api.google_cloud_run_v2_service.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None: the checks only read.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Google Cloud: `logging.logEntries.list`, `run.revisions.list`, `run.services.get`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |

## Steps

1. `module.api.google_cloud_run_v2_service.this`: *Read.* Read the service's settings and conditions.

   ```sh
   gcloud run services describe <SERVICE_NAME> --region <REGION> --project <PROJECT_ID> --format="yaml(metadata.annotations,spec.template.metadata.annotations,status.conditions,status.latestReadyRevisionName,status.traffic)"
   ```

   Expected: The annotations, conditions, latest ready revision and traffic split are printed. Environment variables are left out.

2. `module.api.google_cloud_run_v2_service.this`: *Read.* List the revisions: a new one that never became ready is a common cause.

   ```sh
   gcloud run revisions list --service <SERVICE_NAME> --region <REGION> --project <PROJECT_ID>
   ```

   Expected: The revisions with which are active and ready.

3. `module.api.google_cloud_run_v2_service.this`: *Read.* Read the errors of the last hour.

   ```sh
   gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="<SERVICE_NAME>" AND severity>=ERROR' --freshness 1h --limit 50 --project <PROJECT_ID>
   ```

   Expected: The error entries of the last hour. No output means there are none.
