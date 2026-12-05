# Fail over to another region

Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `google_storage_bucket.assets`
- `google_storage_bucket.assets_dr`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<MANAGED_ZONE>` | Name of the Cloud DNS managed zone. |
| `<RECORD_FQDN>` | Record name that clients use; in Route 53 with the trailing dot, such as api.example.com. |
| `<RECORD_TYPE>` | DNS record type, such as A, AAAA or CNAME. |
| `<STANDBY_ADDRESS>` | Address of the surviving region's endpoint. |
| `<TTL_SECONDS>` | TTL in seconds, the same as the current record or lower. |

## Steps

1. `google_storage_bucket` runs in `europe-west1` (`google_storage_bucket.assets_dr`) and `europe-west2` (`google_storage_bucket.assets`). Decide which region serves; the other is the failed side.

2. `google_storage_bucket.assets`: If `europe-west2` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=google_storage_bucket.assets
   ```

3. `google_storage_bucket.assets_dr`: If `europe-west1` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=google_storage_bucket.assets_dr
   ```

4. Read the record that sends clients to the failed region.

   ```sh
   gcloud dns record-sets list --zone <MANAGED_ZONE> --name <RECORD_FQDN> --project acme-prod-1234
   ```

5. Point the record at the surviving region's address. Note the old rrdatas first: they are the rollback.

   ```sh
   gcloud dns record-sets update <RECORD_FQDN> --zone <MANAGED_ZONE> --type <RECORD_TYPE> --ttl <TTL_SECONDS> --rrdatas <STANDBY_ADDRESS> --project acme-prod-1234
   ```

6. Check the record now holds the new address.

   ```sh
   gcloud dns record-sets list --zone <MANAGED_ZONE> --name <RECORD_FQDN> --project acme-prod-1234
   ```

7. Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.

   ```sh
   terraform -chdir=envs/prod plan -detailed-exitcode
   ```

8. Rollback (fail back): once the failed region is healthy and in sync, reverse the traffic change above with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary.
