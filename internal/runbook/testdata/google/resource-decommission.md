# Decommission a resource

Find what refers to it, back it up, then either take it out of Terraform and keep it, or destroy it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_alloydb_cluster.dr`
- `google_alloydb_cluster.x`
- `google_bigquery_dataset.x`
- `google_bigtable_instance.x`
- `google_cloud_run_service.worker`
- `google_cloud_run_v2_service.api`
- `google_compute_disk.x`
- `google_compute_instance.x`
- `google_filestore_instance.x`
- `google_firestore_database.x`
- `google_redis_instance.x`
- `google_spanner_instance.x`
- `google_sql_database_instance.dr`
- `google_sql_database_instance.main`
- `google_storage_bucket.assets`
- `google_storage_bucket.assets_dr`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Keeping the resource changes nothing for the service. Destroying it breaks whatever still uses it, and cannot be undone.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- Google Cloud: `alloydb.backups.create`, `alloydb.backups.list`, `bigquery.jobs.create`, `bigquery.tables.create`, `bigquery.tables.getData`, `bigquery.tables.get`, `bigquery.tables.list`, `bigtable.backups.create`, `bigtable.backups.read`, `bigtable.tables.readRows`, `cloudsql.instances.export`, `cloudsql.instances.get`, `compute.disks.createSnapshot`, `compute.instances.useReadOnly`, `compute.machineImages.create`, `compute.snapshots.create`, `compute.snapshots.list`, `compute.zoneOperations.get`, `datastore.databases.export`, `file.backups.create`, `file.backups.list`, `file.operations.get`, `redis.instances.export`, `redis.operations.get`, `run.services.get`, `spanner.backups.copy`, `spanner.backups.create`, `spanner.databases.createBackup`, `storage.objects.get`, `storage.objects.list`
- This machine: Read the repository

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ALLOYDB_CLUSTER_ID>` | ID of the live AlloyDB cluster. |
| `<BACKUP_BUCKET_NAME>` | Bucket for the export. It must not be one that is being removed. |
| `<BACKUP_CLUSTER_ID>` | Cluster of the instance that keeps the backup copy. |
| `<BACKUP_DATASET_ID>` | Dataset that keeps the copies. It must not be one that is being removed. |
| `<BACKUP_DIR>` | Local directory for the copy, with enough free space. Keep it private. |
| `<BACKUP_INSTANCE_ID>` | Instance that keeps the backup copy. It must not be one that is being removed. |
| `<BIGTABLE_CLUSTER_ID>` | ID of the Bigtable cluster. |
| `<BIGTABLE_INSTANCE_ID>` | ID of the Bigtable instance. |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<CONFIG_BACKUP_FILE>` | File for the saved settings. It can hold environment variables: keep it private and out of the repository. |
| `<DATABASE_ID>` | ID of the database. |
| `<DATABASE_NAME>` | Name of the live database. |
| `<DATASET_ID>` | ID of the dataset. |
| `<DISK_NAME>` | Name of the live disk. |
| `<DUMP_FILE>` | Name of the dump file. It must not exist yet. |
| `<EXPORT_PREFIX>` | Name prefix for the exported files. |
| `<FILESTORE_INSTANCE_ID>` | ID of the live file server instance. |
| `<IMAGE_NAME>` | Name for the image. It must not exist yet. |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<INSTANCE_NAME>` | Cloud SQL instance ID of the live instance. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<REDIS_NAME>` | Name of the live Redis instance. |
| `<RETENTION>` | How long to keep the backup, such as 30d. |
| `<SAFETY_SNAPSHOT_ID>` | Name for the backup you take before changing anything. It must not exist yet. |
| `<SEARCH_NAME>` | The resource's name in the cloud, as applications would write it. |
| `<SERVICE_NAME>` | Name of the Cloud Run service. |
| `<SHARE_NAME>` | Name of the file share. |
| `<SPANNER_INSTANCE_ID>` | ID of the Spanner instance. |
| `<TABLE_ID>` | ID of the table. |
| `<VM_NAME>` | Name of the virtual machine. |
| `<ZONE>` | Zone of the resource, such as europe-west2-a. |

## Steps

1. `google_alloydb_cluster.dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

   ```sh
   terraform -chdir=envs/prod state show google_alloydb_cluster.dr
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `google_alloydb_cluster.dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

3. `google_alloydb_cluster.dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

   ```sh
   git grep -n <SEARCH_NAME>
   ```

   Expected: Each line that names it, with the file and line number. No output means no match in this repository.

4. `google_alloydb_cluster.dr`: *Change.* Back up: take an on-demand backup. It outlives the cluster.

   ```sh
   gcloud alloydb backups create <SAFETY_SNAPSHOT_ID> --cluster <ALLOYDB_CLUSTER_ID> --region europe-west1 --project acme-prod-1234
   ```

   Expected: The backup is created without an error.

5. `google_alloydb_cluster.dr`: *Read.* Check it is READY.

   ```sh
   gcloud alloydb backups list --region europe-west1 --project acme-prod-1234
   ```

   Expected: The backups with their state and time.

6. `google_alloydb_cluster.dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

7. `google_alloydb_cluster.dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

8. `google_alloydb_cluster.dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

9. `google_alloydb_cluster.dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

10. `google_alloydb_cluster.dr`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

11. `google_alloydb_cluster.dr`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

12. `google_alloydb_cluster.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_alloydb_cluster.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

13. `google_alloydb_cluster.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

14. `google_alloydb_cluster.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

15. `google_alloydb_cluster.x`: *Change.* Back up: take an on-demand backup. It outlives the cluster.

    ```sh
    gcloud alloydb backups create <SAFETY_SNAPSHOT_ID> --cluster <ALLOYDB_CLUSTER_ID> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backup is created without an error.

16. `google_alloydb_cluster.x`: *Read.* Check it is READY.

    ```sh
    gcloud alloydb backups list --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backups with their state and time.

17. `google_alloydb_cluster.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

18. `google_alloydb_cluster.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

19. `google_alloydb_cluster.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

20. `google_alloydb_cluster.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

21. `google_alloydb_cluster.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

22. `google_alloydb_cluster.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

23. `google_bigquery_dataset.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_bigquery_dataset.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

24. `google_bigquery_dataset.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

25. `google_bigquery_dataset.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

26. `google_bigquery_dataset.x`: *Read.* List the tables to keep.

    ```sh
    bq --project_id=acme-prod-1234 ls <DATASET_ID>
    ```

    Expected: The tables of the dataset.

27. `google_bigquery_dataset.x`: *Change.* Back up: copy each table to a dataset that stays.

    ```sh
    bq --project_id=acme-prod-1234 cp --no_clobber <DATASET_ID>.<TABLE_ID> <BACKUP_DATASET_ID>.<TABLE_ID>
    ```

    Expected: The copy job reports success.

28. `google_bigquery_dataset.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

29. `google_bigquery_dataset.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

30. `google_bigquery_dataset.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

31. `google_bigquery_dataset.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

32. `google_bigquery_dataset.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

33. `google_bigquery_dataset.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

34. `google_bigtable_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_bigtable_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

35. `google_bigtable_instance.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

36. `google_bigtable_instance.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

37. `google_bigtable_instance.x`: *Change.* Back up: take a backup of each table.

    ```sh
    gcloud bigtable backups create <SAFETY_SNAPSHOT_ID> --instance <BIGTABLE_INSTANCE_ID> --cluster <BIGTABLE_CLUSTER_ID> --table <TABLE_ID> --retention-period <RETENTION> --project acme-prod-1234
    ```

    Expected: The backup is created without an error.

38. `google_bigtable_instance.x`: *Change.* Copy each backup to another instance, then delete the original: an instance that holds backups cannot be deleted.

    ```sh
    gcloud bigtable backups copy --source-backup <SAFETY_SNAPSHOT_ID> --source-instance <BIGTABLE_INSTANCE_ID> --source-cluster <BIGTABLE_CLUSTER_ID> --destination-backup <SAFETY_SNAPSHOT_ID> --destination-instance <BACKUP_INSTANCE_ID> --destination-cluster <BACKUP_CLUSTER_ID> --retention-period <RETENTION> --project acme-prod-1234
    ```

    Expected: The copy is created without an error.

39. `google_bigtable_instance.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

40. `google_bigtable_instance.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

41. `google_bigtable_instance.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

42. `google_bigtable_instance.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

43. `google_bigtable_instance.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

44. `google_bigtable_instance.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

45. `google_cloud_run_service.worker`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_cloud_run_service.worker
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

46. `google_cloud_run_service.worker`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

47. `google_cloud_run_service.worker`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

48. `google_cloud_run_service.worker`: *Read.* Back up: save the service's definition.

    ```sh
    gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format=export > <CONFIG_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file is not empty.

49. `google_cloud_run_service.worker`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

50. `google_cloud_run_service.worker`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

51. `google_cloud_run_service.worker`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

52. `google_cloud_run_service.worker`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

53. `google_cloud_run_service.worker`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

54. `google_cloud_run_service.worker`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

55. `google_cloud_run_v2_service.api`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_cloud_run_v2_service.api
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

56. `google_cloud_run_v2_service.api`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

57. `google_cloud_run_v2_service.api`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

58. `google_cloud_run_v2_service.api`: *Read.* Back up: save the service's definition.

    ```sh
    gcloud run services describe <SERVICE_NAME> --region europe-west2 --project acme-prod-1234 --format=export > <CONFIG_BACKUP_FILE>
    ```

    Expected: The command ends without an error and the file is not empty.

59. `google_cloud_run_v2_service.api`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

60. `google_cloud_run_v2_service.api`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

61. `google_cloud_run_v2_service.api`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

62. `google_cloud_run_v2_service.api`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

63. `google_cloud_run_v2_service.api`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

64. `google_cloud_run_v2_service.api`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

65. `google_compute_disk.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_compute_disk.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

66. `google_compute_disk.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

67. `google_compute_disk.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

68. `google_compute_disk.x`: *Change.* Back up: take a last snapshot.

    ```sh
    gcloud compute disks snapshot <DISK_NAME> --snapshot-names <SAFETY_SNAPSHOT_ID> --zone <ZONE> --project acme-prod-1234
    ```

    Expected: The snapshot is created without an error.

69. `google_compute_disk.x`: *Read.* Check it is READY.

    ```sh
    gcloud compute snapshots list --filter "sourceDisk~<DISK_NAME>" --project acme-prod-1234
    ```

    Expected: The snapshots of the disk; choose one marked READY.

70. `google_compute_disk.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

71. `google_compute_disk.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

72. `google_compute_disk.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

73. `google_compute_disk.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

74. `google_compute_disk.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

75. `google_compute_disk.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

76. `google_compute_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_compute_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

77. `google_compute_instance.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

78. `google_compute_instance.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

79. `google_compute_instance.x`: *Change.* Back up: make a machine image of the instance and its disks.

    ```sh
    gcloud compute machine-images create <IMAGE_NAME> --source-instance <VM_NAME> --source-instance-zone <ZONE> --project acme-prod-1234
    ```

    Expected: The machine image is created without an error.

80. `google_compute_instance.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

81. `google_compute_instance.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

82. `google_compute_instance.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

83. `google_compute_instance.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

84. `google_compute_instance.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

85. `google_compute_instance.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

86. `google_filestore_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_filestore_instance.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

87. `google_filestore_instance.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

88. `google_filestore_instance.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

89. `google_filestore_instance.x`: *Change.* Back up: take a last backup of each share.

    ```sh
    gcloud filestore backups create <SAFETY_SNAPSHOT_ID> --instance <FILESTORE_INSTANCE_ID> --instance-zone <ZONE> --file-share <SHARE_NAME> --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backup is created without an error.

90. `google_filestore_instance.x`: *Read.* Check it is READY.

    ```sh
    gcloud filestore backups list --region europe-west2 --project acme-prod-1234
    ```

    Expected: The backups with their state and source.

91. `google_filestore_instance.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

92. `google_filestore_instance.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

93. `google_filestore_instance.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

94. `google_filestore_instance.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

95. `google_filestore_instance.x`: *Read.* Check the address is no longer listed.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

96. `google_filestore_instance.x`: *Read.* Check nothing else is left to change: exit code 0.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

97. `google_firestore_database.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

    ```sh
    terraform -chdir=envs/prod state show google_firestore_database.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

98. `google_firestore_database.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

99. `google_firestore_database.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

    ```sh
    git grep -n <SEARCH_NAME>
    ```

    Expected: Each line that names it, with the file and line number. No output means no match in this repository.

100. `google_firestore_database.x`: *Change.* Back up: export the database to a bucket that stays.

     ```sh
     gcloud firestore export gs://<BUCKET_NAME>/<EXPORT_PREFIX> --database <DATABASE_ID> --project acme-prod-1234
     ```

     Expected: The export operation is returned or finishes without an error.

101. `google_firestore_database.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

102. `google_firestore_database.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

103. `google_firestore_database.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

104. `google_firestore_database.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

105. `google_firestore_database.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

106. `google_firestore_database.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

107. `google_redis_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show google_redis_instance.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

108. `google_redis_instance.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

109. `google_redis_instance.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

110. `google_redis_instance.x`: *Change.* Back up: export the data to a bucket that stays.

     ```sh
     gcloud redis instances export gs://<BUCKET_NAME>/<DUMP_FILE> <REDIS_NAME> --region europe-west2 --project acme-prod-1234
     ```

     Expected: The export finishes without an error.

111. `google_redis_instance.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

112. `google_redis_instance.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

113. `google_redis_instance.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

114. `google_redis_instance.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

115. `google_redis_instance.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

116. `google_redis_instance.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

117. `google_spanner_instance.x`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show google_spanner_instance.x
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

118. `google_spanner_instance.x`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

119. `google_spanner_instance.x`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

120. `google_spanner_instance.x`: *Change.* Back up: take a backup of each database.

     ```sh
     gcloud spanner backups create <SAFETY_SNAPSHOT_ID> --instance <SPANNER_INSTANCE_ID> --database <DATABASE_ID> --retention-period <RETENTION> --project acme-prod-1234
     ```

     Expected: The backup is created without an error.

121. `google_spanner_instance.x`: *Change.* Copy each backup to another instance: an instance cannot be deleted while it holds backups.

     ```sh
     gcloud spanner backups copy --source-backup <SAFETY_SNAPSHOT_ID> --source-instance <SPANNER_INSTANCE_ID> --destination-backup <SAFETY_SNAPSHOT_ID> --destination-instance <BACKUP_INSTANCE_ID> --retention-period <RETENTION> --project acme-prod-1234
     ```

     Expected: The copy is created without an error.

122. `google_spanner_instance.x`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

123. `google_spanner_instance.x`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

124. `google_spanner_instance.x`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

125. `google_spanner_instance.x`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

126. `google_spanner_instance.x`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

127. `google_spanner_instance.x`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

128. `google_sql_database_instance.dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show google_sql_database_instance.dr
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

129. `google_sql_database_instance.dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

130. `google_sql_database_instance.dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

131. `google_sql_database_instance.dr`: *Change.* Back up: export each database to a bucket that stays. The instance's service account needs write access to it.

     ```sh
     gcloud sql export sql <INSTANCE_NAME> gs://<BACKUP_BUCKET_NAME>/<DUMP_FILE> --database <DATABASE_NAME> --project acme-prod-1234
     ```

     Expected: The export finishes without an error.

132. `google_sql_database_instance.dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

133. `google_sql_database_instance.dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

134. `google_sql_database_instance.dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

135. `google_sql_database_instance.dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

136. `google_sql_database_instance.dr`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

137. `google_sql_database_instance.dr`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

138. `google_sql_database_instance.main`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show google_sql_database_instance.main
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

139. `google_sql_database_instance.main`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

140. `google_sql_database_instance.main`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

141. `google_sql_database_instance.main`: *Change.* Back up: export each database to a bucket that stays. The instance's service account needs write access to it.

     ```sh
     gcloud sql export sql <INSTANCE_NAME> gs://<BACKUP_BUCKET_NAME>/<DUMP_FILE> --database <DATABASE_NAME> --project acme-prod-1234
     ```

     Expected: The export finishes without an error.

142. `google_sql_database_instance.main`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

143. `google_sql_database_instance.main`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

144. `google_sql_database_instance.main`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

145. `google_sql_database_instance.main`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

146. `google_sql_database_instance.main`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

147. `google_sql_database_instance.main`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

148. `google_storage_bucket.assets`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show google_storage_bucket.assets
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

149. `google_storage_bucket.assets`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

150. `google_storage_bucket.assets`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

151. `google_storage_bucket.assets`: *Read.* Back up: copy the current objects. Older generations are not copied by this.

     ```sh
     gcloud storage cp --recursive gs://<BUCKET_NAME> <BACKUP_DIR> --project acme-prod-1234
     ```

     Expected: The copy completes without an error.

152. `google_storage_bucket.assets`: A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.

153. `google_storage_bucket.assets`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

154. `google_storage_bucket.assets`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

155. `google_storage_bucket.assets`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

156. `google_storage_bucket.assets`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

157. `google_storage_bucket.assets`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

158. `google_storage_bucket.assets`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

159. `google_storage_bucket.assets_dr`: *Read.* Confirm Terraform tracks the resource you are about to remove.

     ```sh
     terraform -chdir=envs/prod state show google_storage_bucket.assets_dr
     ```

     Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

160. `google_storage_bucket.assets_dr`: The code shows nothing in this environment referring to it. That is not proof that nothing uses it.

161. `google_storage_bucket.assets_dr`: *Read.* Search the repository for the resource's name. Also ask the teams that use it: code in other repositories, scripts and applications do not show here.

     ```sh
     git grep -n <SEARCH_NAME>
     ```

     Expected: Each line that names it, with the file and line number. No output means no match in this repository.

162. `google_storage_bucket.assets_dr`: *Read.* Back up: copy the current objects. Older generations are not copied by this.

     ```sh
     gcloud storage cp --recursive gs://<BUCKET_NAME> <BACKUP_DIR> --project acme-prod-1234
     ```

     Expected: The copy completes without an error.

163. `google_storage_bucket.assets_dr`: A bucket cannot be destroyed while it holds anything. Emptying it, or `force_destroy = true` applied on its own first, deletes every object for good, older versions included, which the copy above does not have.

164. `google_storage_bucket.assets_dr`: Choose one. Keep it running, outside Terraform: delete the resource block and add a `removed` block whose `from` is this address without any index, with `destroy = false` in its `lifecycle` block. This needs Terraform 1.7 or OpenTofu 1.7 (with OpenTofu before 1.9, leave the `lifecycle` block out).

165. `google_storage_bucket.assets_dr`: Or destroy it. Anything written after the backup is not in it, so stop the writers first and back up again if they kept writing. Delete the resource block. In a module used more than once, this removes it from every use. If it has deletion protection or `prevent_destroy`, turn that off in a change of its own, on purpose.

166. `google_storage_bucket.assets_dr`: *Read.* Plan and save the plan. Keeping: it must say the resource will no longer be managed, and destroy nothing. Destroying: read every line that is destroyed or replaced.

     ```sh
     terraform -chdir=envs/prod plan -out=<PLAN_FILE>
     ```

     Expected: The plan ends without an error and names the file it was saved to.

167. `google_storage_bucket.assets_dr`: *Destroy.* Apply exactly that plan. A destroy cannot be undone.

     ```sh
     terraform -chdir=envs/prod apply <PLAN_FILE>
     ```

     Expected: The apply ends with "Apply complete", with the counts the plan showed.

168. `google_storage_bucket.assets_dr`: *Read.* Check the address is no longer listed.

     ```sh
     terraform -chdir=envs/prod state list
     ```

     Expected: One address per line.

169. `google_storage_bucket.assets_dr`: *Read.* Check nothing else is left to change: exit code 0.

     ```sh
     terraform -chdir=envs/prod plan -detailed-exitcode
     ```

     Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_alloydb_cluster.dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import google_alloydb_cluster.dr <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

2. `google_alloydb_cluster.dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

3. `google_alloydb_cluster.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import google_alloydb_cluster.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

4. `google_alloydb_cluster.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

5. `google_bigquery_dataset.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import google_bigquery_dataset.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

6. `google_bigquery_dataset.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

7. `google_bigtable_instance.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import google_bigtable_instance.x <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

8. `google_bigtable_instance.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

9. `google_cloud_run_service.worker`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

   ```sh
   terraform -chdir=envs/prod import google_cloud_run_service.worker <IMPORT_ID>
   ```

   Expected: Terraform reports "Import successful".

10. `google_cloud_run_service.worker`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

11. `google_cloud_run_v2_service.api`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_cloud_run_v2_service.api <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

12. `google_cloud_run_v2_service.api`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

13. `google_compute_disk.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_compute_disk.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

14. `google_compute_disk.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

15. `google_compute_instance.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_compute_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

16. `google_compute_instance.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

17. `google_filestore_instance.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_filestore_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

18. `google_filestore_instance.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

19. `google_firestore_database.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_firestore_database.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

20. `google_firestore_database.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

21. `google_redis_instance.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_redis_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

22. `google_redis_instance.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

23. `google_spanner_instance.x`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_spanner_instance.x <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

24. `google_spanner_instance.x`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

25. `google_sql_database_instance.dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_sql_database_instance.dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

26. `google_sql_database_instance.dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

27. `google_sql_database_instance.main`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_sql_database_instance.main <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

28. `google_sql_database_instance.main`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

29. `google_storage_bucket.assets`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_storage_bucket.assets <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

30. `google_storage_bucket.assets`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.

31. `google_storage_bucket.assets_dr`: *Change.* After keeping it: restore the block, remove the `removed` block and import it. `<IMPORT_ID>` is its identifier.

    ```sh
    terraform -chdir=envs/prod import google_storage_bucket.assets_dr <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

32. `google_storage_bucket.assets_dr`: After destroying it: revert the code, apply, and restore the data from the backup the steps took. The new resource has new identifiers.
