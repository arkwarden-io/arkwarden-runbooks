# Change a DNS record

Save the zone, change the record in code, apply the saved plan and check the answer. The way back is the previous code.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_route53_record.x`
- `aws_route53_zone.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Clients move to the new answer as their cached one expires. A wrong record cuts them off for at least the TTL.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- AWS: `route53:ListResourceRecordSets`, `route53:TestDNSAnswer`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<HOSTED_ZONE_ID>` | ID of the Route 53 hosted zone that holds the record. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<RECORD_FQDN>` | Record name that clients use, with the trailing dot, such as api.example.com. |
| `<RECORD_TYPE>` | DNS record type, such as A, AAAA or CNAME. |
| `<ZONE_BACKUP_FILE>` | File for the copy of the zone's records. |

## Steps

1. `aws_route53_record.x`: *Read.* Confirm Terraform tracks what you are about to change.

   ```sh
   terraform -chdir=envs/prod state show aws_route53_record.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `aws_route53_record.x`: *Read.* Back up the zone's records to a file.

   ```sh
   aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> > <ZONE_BACKUP_FILE>
   ```

   Expected: The command returns with no output and the file holds the records.

3. `aws_route53_record.x`: *Read.* Read the record as it is now.

   ```sh
   aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --query "ResourceRecordSets[?Name=='<RECORD_FQDN>']"
   ```

   Expected: The record and the values it points at now.

4. `aws_route53_record.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

5. `aws_route53_record.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

6. `aws_route53_record.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

7. `aws_route53_record.x`: *Destroy.* Apply exactly that plan.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

8. `aws_route53_record.x`: *Read.* Check what Route 53 answers. Clients may hold the old value until its TTL ends. This works for public zones only: for a private zone, run dig from inside a linked VPC.

   ```sh
   aws route53 test-dns-answer --hosted-zone-id <HOSTED_ZONE_ID> --record-name <RECORD_FQDN> --record-type <RECORD_TYPE>
   ```

   Expected: The answer holds the value clients should now get.

9. `aws_route53_zone.x`: *Read.* Confirm Terraform tracks what you are about to change.

   ```sh
   terraform -chdir=envs/prod state show aws_route53_zone.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

10. `aws_route53_zone.x`: *Read.* Back up the zone's records to a file.

    ```sh
    aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> > <ZONE_BACKUP_FILE>
    ```

    Expected: The command returns with no output and the file holds the records.

11. `aws_route53_zone.x`: *Read.* Read the record as it is now.

    ```sh
    aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --query "ResourceRecordSets[?Name=='<RECORD_FQDN>']"
    ```

    Expected: The record and the values it points at now.

12. `aws_route53_zone.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

13. `aws_route53_zone.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

14. `aws_route53_zone.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

15. `aws_route53_zone.x`: *Destroy.* Apply exactly that plan.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

16. `aws_route53_zone.x`: *Read.* Check what Route 53 answers. Clients may hold the old value until its TTL ends. This works for public zones only: for a private zone, run dig from inside a linked VPC.

    ```sh
    aws route53 test-dns-answer --hosted-zone-id <HOSTED_ZONE_ID> --record-name <RECORD_FQDN> --record-type <RECORD_TYPE>
    ```

    Expected: The answer holds the value clients should now get.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_route53_record.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

2. `aws_route53_record.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

3. `aws_route53_zone.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

4. `aws_route53_zone.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.
