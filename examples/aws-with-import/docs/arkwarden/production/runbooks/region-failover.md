# Fail over to another region

Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `aws_db_instance.replica`
- `aws_s3_bucket.assets`
- `aws_s3_bucket.assets_dr`
- `module.database.aws_db_instance.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CHANGE_BATCH_FILE>` | JSON change batch that UPSERTs the record to the surviving region. |
| `<CHANGE_ID>` | Change ID that change-resource-record-sets returned. |
| `<DB_INSTANCE_ID>` | Identifier of the RDS instance, from the console or `aws rds describe-db-instances`. |
| `<HOSTED_ZONE_ID>` | ID of the Route 53 hosted zone that holds the record. |
| `<RECORD_FQDN>` | Record name that clients use, with the trailing dot, such as api.example.com. |
| `<RECORD_TYPE>` | DNS record type, such as A, AAAA or CNAME. |

## Steps

1. `aws_db_instance` runs in `eu-west-1` (`aws_db_instance.replica`) and `eu-west-2` (`module.database.aws_db_instance.this`). Decide which region serves; the other is the failed side.

2. `aws_db_instance.replica`: If `eu-west-1` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_db_instance.replica
   ```

3. `aws_db_instance.replica`: If this is the replica and the primary region is down, promote it. Promotion is one way: it leaves replication for good.

   ```sh
   aws rds promote-read-replica --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID>
   ```

4. `module.database.aws_db_instance.this`: If `eu-west-2` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=module.database.aws_db_instance.this
   ```

5. `module.database.aws_db_instance.this`: If this is the replica and the primary region is down, promote it. Promotion is one way: it leaves replication for good.

   ```sh
   aws rds promote-read-replica --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID>
   ```

6. `aws_s3_bucket` runs in `eu-west-1` (`aws_s3_bucket.assets_dr`) and `eu-west-2` (`aws_s3_bucket.assets`). Decide which region serves; the other is the failed side.

7. `aws_s3_bucket.assets`: If `eu-west-2` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_s3_bucket.assets
   ```

8. `aws_s3_bucket.assets_dr`: If `eu-west-1` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_s3_bucket.assets_dr
   ```

9. Read the record that sends clients to the failed region.

   ```sh
   aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --query "ResourceRecordSets[?Name=='<RECORD_FQDN>']"
   ```

10. Write a change batch that UPSERTs the record to the surviving region's endpoint. Keep the batch that restores the old value: it is the rollback.

11. Apply the change batch.

    ```sh
    aws route53 change-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --change-batch file://<CHANGE_BATCH_FILE>
    ```

12. Wait until the change reads INSYNC.

    ```sh
    aws route53 get-change --id <CHANGE_ID>
    ```

13. Check what Route 53 answers now.

    ```sh
    aws route53 test-dns-answer --hosted-zone-id <HOSTED_ZONE_ID> --record-name <RECORD_FQDN> --record-type <RECORD_TYPE>
    ```

14. Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

15. Rollback (fail back): once the failed region is healthy and in sync, reverse the traffic change above with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary.
