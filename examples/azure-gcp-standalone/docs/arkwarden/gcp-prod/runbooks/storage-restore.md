# Restore objects in storage

Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.exports.google_storage_bucket.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<GENERATION>` | Generation number of the object version, shown after # in the listing. |
| `<OBJECT_NAME>` | Name of the object to restore. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |

## Steps

1. `module.exports.google_storage_bucket.this`: Check versioning_enabled and the soft delete policy. Without either, deleted objects cannot be recovered.

   ```sh
   gcloud storage buckets describe gs://<BUCKET_NAME> --project <PROJECT_ID>
   ```

2. `module.exports.google_storage_bucket.this`: Overwritten object: list its versions. The generation follows the #.

   ```sh
   gcloud storage ls --all-versions gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

3. `module.exports.google_storage_bucket.this`: Deleted object: list soft-deleted objects.

   ```sh
   gcloud storage ls --soft-deleted gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

4. `module.exports.google_storage_bucket.this`: Restore the soft-deleted object at the chosen generation.

   ```sh
   gcloud storage restore gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION>
   ```

5. `module.exports.google_storage_bucket.this`: Overwritten object: copy the good generation over the live object.

   ```sh
   gcloud storage cp gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION> gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

6. `module.exports.google_storage_bucket.this`: Check the object: size, generation and update time.

   ```sh
   gcloud storage objects describe gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

7. `module.exports.google_storage_bucket.this`: Terraform: expect no changes. A diff on versioning or soft delete means the code and the bucket disagree, and the next recovery may not work.

   ```sh
   terraform -chdir=envs/gcp-prod plan -target=module.exports.google_storage_bucket.this
   ```

8. `module.exports.google_storage_bucket.this`: Rollback: a restore only adds a generation. To undo it, copy the previous generation back the same way.
