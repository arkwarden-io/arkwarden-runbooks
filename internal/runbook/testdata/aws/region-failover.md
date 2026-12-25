# Fail over to another region

Move traffic to the surviving region and reconcile Terraform afterwards. The model does not say which region is primary: decide that first.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_rds_cluster.reports`
- `aws_rds_cluster.reports_dr`
- `module.db.aws_db_instance.main`
- `module.db_dr.aws_db_instance.replica`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: An interruption for clients until DNS answers change. Writes not yet replicated are lost, and promoting a replica cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- AWS: `rds:AddTagsToResource`, `rds:DescribeDBClusters`, `rds:DescribeDBInstances`, `rds:PromoteReadReplicaDBCluster`, `rds:PromoteReadReplica`, `route53:ChangeResourceRecordSets`, `route53:GetChange`, `route53:ListResourceRecordSets`, `route53:TestDNSAnswer`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CHANGE_BATCH_FILE>` | JSON change batch that UPSERTs the record to the surviving region. |
| `<CHANGE_ID>` | Change ID that change-resource-record-sets returned. |
| `<DB_CLUSTER_ID>` | Identifier of the database cluster. |
| `<DB_INSTANCE_ID>` | Identifier of the RDS instance, from the console or `aws rds describe-db-instances`. |
| `<HOSTED_ZONE_ID>` | ID of the Route 53 hosted zone that holds the record. |
| `<RECORD_FQDN>` | Record name that clients use, with the trailing dot, such as api.example.com. |
| `<RECORD_TYPE>` | DNS record type, such as A, AAAA or CNAME. |

## Steps

1. `aws_db_instance` runs in `eu-west-1` (`module.db.aws_db_instance.main`) and `eu-west-2` (`module.db_dr.aws_db_instance.replica`). Decide which region serves; the other is the failed side.

2. `module.db.aws_db_instance.main`: *Read.* If `eu-west-1` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=module.db.aws_db_instance.main
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

3. `module.db.aws_db_instance.main`: *Destroy.* If this is the replica and the primary region is down, promote it. Promotion is one way: it leaves replication for good.

   ```sh
   aws rds promote-read-replica --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID>
   ```

   Expected: The instance is returned; it leaves the replica state over the next minutes.

4. `module.db.aws_db_instance.main`: *Read.* Wait for the promotion: repeat until the status is available and no replication source is shown. Only then send clients there.

   ```sh
   aws rds describe-db-instances --region eu-west-1 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,ReadReplicaSourceDBInstanceIdentifier]" --output text
   ```

   Expected: available and None: the instance no longer replicates.

5. `module.db_dr.aws_db_instance.replica`: *Read.* If `eu-west-2` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=module.db_dr.aws_db_instance.replica
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

6. `module.db_dr.aws_db_instance.replica`: *Destroy.* If this is the replica and the primary region is down, promote it. Promotion is one way: it leaves replication for good.

   ```sh
   aws rds promote-read-replica --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID>
   ```

   Expected: The instance is returned; it leaves the replica state over the next minutes.

7. `module.db_dr.aws_db_instance.replica`: *Read.* Wait for the promotion: repeat until the status is available and no replication source is shown. Only then send clients there.

   ```sh
   aws rds describe-db-instances --region eu-west-2 --db-instance-identifier <DB_INSTANCE_ID> --query "DBInstances[0].[DBInstanceStatus,ReadReplicaSourceDBInstanceIdentifier]" --output text
   ```

   Expected: available and None: the instance no longer replicates.

8. `aws_rds_cluster` runs in `eu-west-1` (`aws_rds_cluster.reports`) and `eu-west-2` (`aws_rds_cluster.reports_dr`). Decide which region serves; the other is the failed side.

9. `aws_rds_cluster.reports`: *Read.* If `eu-west-1` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_rds_cluster.reports
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

10. `aws_rds_cluster.reports`: *Destroy.* If this is the replica cluster and the primary region is down, promote it. Promotion is one way: it leaves replication for good. A member of an Aurora global database is not promoted this way: use `failover-global-cluster` instead.

    ```sh
    aws rds promote-read-replica-db-cluster --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID>
    ```

    Expected: The cluster is returned; it leaves the replica state over the next minutes.

11. `aws_rds_cluster.reports`: *Read.* Wait for the promotion: repeat until the status is available and no replication source is shown. Only then send clients there.

    ```sh
    aws rds describe-db-clusters --region eu-west-1 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,ReplicationSourceIdentifier]" --output text
    ```

    Expected: available and None: the cluster no longer replicates.

12. `aws_rds_cluster.reports_dr`: *Read.* If `eu-west-2` is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_rds_cluster.reports_dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

13. `aws_rds_cluster.reports_dr`: *Destroy.* If this is the replica cluster and the primary region is down, promote it. Promotion is one way: it leaves replication for good. A member of an Aurora global database is not promoted this way: use `failover-global-cluster` instead.

    ```sh
    aws rds promote-read-replica-db-cluster --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID>
    ```

    Expected: The cluster is returned; it leaves the replica state over the next minutes.

14. `aws_rds_cluster.reports_dr`: *Read.* Wait for the promotion: repeat until the status is available and no replication source is shown. Only then send clients there.

    ```sh
    aws rds describe-db-clusters --region eu-west-2 --db-cluster-identifier <DB_CLUSTER_ID> --query "DBClusters[0].[Status,ReplicationSourceIdentifier]" --output text
    ```

    Expected: available and None: the cluster no longer replicates.

15. *Read.* Read the record that sends clients to the failed region.

    ```sh
    aws route53 list-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --query "ResourceRecordSets[?Name=='<RECORD_FQDN>']"
    ```

    Expected: The record and the values it points at now.

16. Write a change batch that UPSERTs the record to the surviving region's endpoint. Keep the batch that restores the old value: it is the rollback.

17. *Destroy.* Apply the change batch. It overwrites the record, so write the batch that restores it first.

    ```sh
    aws route53 change-resource-record-sets --hosted-zone-id <HOSTED_ZONE_ID> --change-batch file://<CHANGE_BATCH_FILE>
    ```

    Expected: A change id is returned with the status PENDING.

18. *Read.* Wait until the change reads INSYNC.

    ```sh
    aws route53 wait resource-record-sets-changed --id <CHANGE_ID>
    ```

    Expected: The command returns with no output once the change is INSYNC. If it gives up first (exit code 255), run it again.

19. *Read.* Check what Route 53 answers now. This works for public zones only.

    ```sh
    aws route53 test-dns-answer --hosted-zone-id <HOSTED_ZONE_ID> --record-name <RECORD_FQDN> --record-type <RECORD_TYPE>
    ```

    Expected: The answer holds the value clients should now get.

20. *Read.* Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. Fail back. Once the failed region is healthy and in sync, reverse the traffic change of the steps with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary.
