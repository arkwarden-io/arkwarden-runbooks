# Fail over to another region

Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_storage_bucket.assets`
- `google_storage_bucket.assets_dr`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: An interruption for clients until DNS answers change. Writes not yet replicated are lost, and a promotion cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Google Cloud: `dns.changes.create`, `dns.resourceRecordSets.list`, `dns.resourceRecordSets.update`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<MANAGED_ZONE>` | Name of the Cloud DNS managed zone. |
| `<RECORD_FQDN>` | Record name that clients use, with the trailing dot, such as api.example.com. |
| `<RECORD_TYPE>` | DNS record type, such as A, AAAA or CNAME. |
| `<STANDBY_ADDRESS>` | Address of the surviving region's endpoint. |
| `<TTL_SECONDS>` | TTL in seconds, the same as the current record or lower. |

## Steps

1. `google_storage_bucket` runs in `europe-west1` (`google_storage_bucket.assets_dr`) and `europe-west2` (`google_storage_bucket.assets`). Decide which region serves; the other is the failed side.

2. `google_storage_bucket.assets`: *Read.* If `europe-west2` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=google_storage_bucket.assets
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

3. `google_storage_bucket.assets_dr`: *Read.* If `europe-west1` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=google_storage_bucket.assets_dr
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

4. *Read.* Read the record that sends clients to the failed region.

   ```sh
   gcloud dns record-sets list --zone <MANAGED_ZONE> --name <RECORD_FQDN> --project acme-prod-1234
   ```

   Expected: The record and the values it points at now.

5. *Destroy.* Point the record at the surviving region's address. Note the old rrdatas first: they are the rollback.

   ```sh
   gcloud dns record-sets update <RECORD_FQDN> --zone <MANAGED_ZONE> --type <RECORD_TYPE> --ttl <TTL_SECONDS> --rrdatas <STANDBY_ADDRESS> --project acme-prod-1234
   ```

   Expected: The record is returned with the new address.

6. *Read.* Check the record now holds the new address.

   ```sh
   gcloud dns record-sets list --zone <MANAGED_ZONE> --name <RECORD_FQDN> --project acme-prod-1234
   ```

   Expected: The record and the values it points at now.

7. *Read.* Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.

   ```sh
   terraform -chdir=envs/prod plan -detailed-exitcode
   ```

   Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. Fail back. Once the failed region is healthy and in sync, reverse the traffic change of the steps with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary.
