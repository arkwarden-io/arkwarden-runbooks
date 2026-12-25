# Change a DNS record

Save the zone, change the record in code, apply the saved plan and check the answer. The way back is the previous code.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_dns_managed_zone.x`
- `google_dns_record_set.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Clients move to the new answer as their cached one expires. A wrong record cuts them off for at least the TTL.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- Google Cloud: `dns.resourceRecordSets.list`
- This machine: Reach a DNS resolver that knows the zone

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<MANAGED_ZONE>` | Name of the Cloud DNS managed zone. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<RECORD_FQDN>` | Record name that clients use, with the trailing dot, such as api.example.com. |
| `<RECORD_TYPE>` | DNS record type, such as A, AAAA or CNAME. |
| `<ZONE_BACKUP_FILE>` | File for the copy of the zone's records. |

## Steps

1. `google_dns_managed_zone.x`: *Read.* Confirm Terraform tracks what you are about to change.

   ```sh
   terraform -chdir=envs/prod state show google_dns_managed_zone.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `google_dns_managed_zone.x`: *Read.* Back up the zone to a file.

   ```sh
   gcloud dns record-sets export <ZONE_BACKUP_FILE> --zone <MANAGED_ZONE> --zone-file-format --project acme-prod-1234
   ```

   Expected: The zone file is written.

3. `google_dns_managed_zone.x`: *Read.* Read the record as it is now.

   ```sh
   gcloud dns record-sets list --zone <MANAGED_ZONE> --name <RECORD_FQDN> --project acme-prod-1234
   ```

   Expected: The record and the values it points at now.

4. `google_dns_managed_zone.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

5. `google_dns_managed_zone.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

6. `google_dns_managed_zone.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

7. `google_dns_managed_zone.x`: *Destroy.* Apply exactly that plan.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

8. `google_dns_managed_zone.x`: *Read.* Check the answer. Clients may hold the old value until its TTL ends. A private zone resolves only inside its networks.

   ```sh
   dig <RECORD_FQDN> <RECORD_TYPE> +short
   ```

   Expected: The value you expect, one per line. No output means no answer.

9. `google_dns_record_set.x`: *Read.* Confirm Terraform tracks what you are about to change.

   ```sh
   terraform -chdir=envs/prod state show google_dns_record_set.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

10. `google_dns_record_set.x`: *Read.* Back up the zone to a file.

    ```sh
    gcloud dns record-sets export <ZONE_BACKUP_FILE> --zone <MANAGED_ZONE> --zone-file-format --project acme-prod-1234
    ```

    Expected: The zone file is written.

11. `google_dns_record_set.x`: *Read.* Read the record as it is now.

    ```sh
    gcloud dns record-sets list --zone <MANAGED_ZONE> --name <RECORD_FQDN> --project acme-prod-1234
    ```

    Expected: The record and the values it points at now.

12. `google_dns_record_set.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

13. `google_dns_record_set.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

14. `google_dns_record_set.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

15. `google_dns_record_set.x`: *Destroy.* Apply exactly that plan.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

16. `google_dns_record_set.x`: *Read.* Check the answer. Clients may hold the old value until its TTL ends. A private zone resolves only inside its networks.

    ```sh
    dig <RECORD_FQDN> <RECORD_TYPE> +short
    ```

    Expected: The value you expect, one per line. No output means no answer.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_dns_managed_zone.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

2. `google_dns_managed_zone.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

3. `google_dns_record_set.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

4. `google_dns_record_set.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.
