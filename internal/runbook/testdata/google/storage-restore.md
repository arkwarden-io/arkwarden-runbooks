# Restore objects in storage

Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `google_storage_bucket.assets`
- `google_storage_bucket.assets_dr`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<GENERATION>` | Generation number of the object version, shown after # in the listing. |
| `<OBJECT_NAME>` | Name of the object to restore. |

## Steps

1. `google_storage_bucket.assets`: Check versioning_enabled and the soft delete policy. Without either, deleted objects cannot be recovered.

   ```sh
   gcloud storage buckets describe gs://<BUCKET_NAME> --project acme-prod-1234
   ```

2. `google_storage_bucket.assets`: Overwritten object: list its versions. The generation follows the #.

   ```sh
   gcloud storage ls --all-versions gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

3. `google_storage_bucket.assets`: Deleted object: list soft-deleted objects.

   ```sh
   gcloud storage ls --soft-deleted gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

4. `google_storage_bucket.assets`: Restore the soft-deleted object at the chosen generation.

   ```sh
   gcloud storage restore gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION>
   ```

5. `google_storage_bucket.assets`: Overwritten object: copy the good generation over the live object.

   ```sh
   gcloud storage cp gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION> gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

6. `google_storage_bucket.assets`: Check the object: size, generation and update time.

   ```sh
   gcloud storage objects describe gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

7. `google_storage_bucket.assets`: Terraform: expect no changes. A diff on versioning or soft delete means the code and the bucket disagree, and the next recovery may not work.

   ```sh
   terraform -chdir=envs/prod plan -target=google_storage_bucket.assets
   ```

8. `google_storage_bucket.assets`: Rollback: a restore only adds a generation. To undo it, copy the previous generation back the same way.

9. `google_storage_bucket.assets_dr`: Check versioning_enabled and the soft delete policy. Without either, deleted objects cannot be recovered.

   ```sh
   gcloud storage buckets describe gs://<BUCKET_NAME> --project acme-prod-1234
   ```

10. `google_storage_bucket.assets_dr`: Overwritten object: list its versions. The generation follows the #.

    ```sh
    gcloud storage ls --all-versions gs://<BUCKET_NAME>/<OBJECT_NAME>
    ```

11. `google_storage_bucket.assets_dr`: Deleted object: list soft-deleted objects.

    ```sh
    gcloud storage ls --soft-deleted gs://<BUCKET_NAME>/<OBJECT_NAME>
    ```

12. `google_storage_bucket.assets_dr`: Restore the soft-deleted object at the chosen generation.

    ```sh
    gcloud storage restore gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION>
    ```

13. `google_storage_bucket.assets_dr`: Overwritten object: copy the good generation over the live object.

    ```sh
    gcloud storage cp gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION> gs://<BUCKET_NAME>/<OBJECT_NAME>
    ```

14. `google_storage_bucket.assets_dr`: Check the object: size, generation and update time.

    ```sh
    gcloud storage objects describe gs://<BUCKET_NAME>/<OBJECT_NAME>
    ```

15. `google_storage_bucket.assets_dr`: Terraform: expect no changes. A diff on versioning or soft delete means the code and the bucket disagree, and the next recovery may not work.

    ```sh
    terraform -chdir=envs/prod plan -target=google_storage_bucket.assets_dr
    ```

16. `google_storage_bucket.assets_dr`: Rollback: a restore only adds a generation. To undo it, copy the previous generation back the same way.
