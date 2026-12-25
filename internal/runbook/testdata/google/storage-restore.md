# Restore objects in storage

Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_storage_bucket.assets`
- `google_storage_bucket.assets_dr`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None for the application's other data. The restored objects change under anything that reads them.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Google Cloud: `storage.buckets.get`, `storage.objects.create`, `storage.objects.delete`, `storage.objects.get`, `storage.objects.list`, `storage.objects.restore`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<GENERATION>` | Generation number of the object version, shown after # in the listing. |
| `<OBJECT_NAME>` | Name of the object to restore. |

## Steps

1. `google_storage_bucket.assets`: *Read.* Check versioning_enabled and the soft delete policy. Without either, deleted objects cannot be recovered.

   ```sh
   gcloud storage buckets describe gs://<BUCKET_NAME> --project acme-prod-1234
   ```

   Expected: versioning_enabled is true or a soft delete policy is shown.

2. `google_storage_bucket.assets`: *Read.* Overwritten object, or one deleted while versioning was on (it is then an older version, not a soft-deleted object): list its versions. The generation follows the #.

   ```sh
   gcloud storage ls --all-versions gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

   Expected: One line per version, each ending in # and its generation.

3. `google_storage_bucket.assets`: *Read.* Deleted object: list soft-deleted objects.

   ```sh
   gcloud storage ls --soft-deleted gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

   Expected: The soft-deleted objects with their generations.

4. `google_storage_bucket.assets`: *Destroy.* Restore the soft-deleted object at the chosen generation.

   ```sh
   gcloud storage restore gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION>
   ```

   Expected: The object is restored without an error.

5. `google_storage_bucket.assets`: *Destroy.* Overwritten object, or one deleted while versioning was on: copy the good generation to the object's own name.

   ```sh
   gcloud storage cp gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION> gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

   Expected: The copy completes without an error.

6. `google_storage_bucket.assets`: *Read.* Check the object: size, generation and update time.

   ```sh
   gcloud storage objects describe gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

   Expected: The size, generation and update time of the object you brought back.

7. `google_storage_bucket.assets`: *Read.* Terraform: expect no changes. A diff on versioning or soft delete means the code and the bucket disagree, and the next recovery may not work.

   ```sh
   terraform -chdir=envs/prod plan -target=google_storage_bucket.assets
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

8. `google_storage_bucket.assets_dr`: *Read.* Check versioning_enabled and the soft delete policy. Without either, deleted objects cannot be recovered.

   ```sh
   gcloud storage buckets describe gs://<BUCKET_NAME> --project acme-prod-1234
   ```

   Expected: versioning_enabled is true or a soft delete policy is shown.

9. `google_storage_bucket.assets_dr`: *Read.* Overwritten object, or one deleted while versioning was on (it is then an older version, not a soft-deleted object): list its versions. The generation follows the #.

   ```sh
   gcloud storage ls --all-versions gs://<BUCKET_NAME>/<OBJECT_NAME>
   ```

   Expected: One line per version, each ending in # and its generation.

10. `google_storage_bucket.assets_dr`: *Read.* Deleted object: list soft-deleted objects.

    ```sh
    gcloud storage ls --soft-deleted gs://<BUCKET_NAME>/<OBJECT_NAME>
    ```

    Expected: The soft-deleted objects with their generations.

11. `google_storage_bucket.assets_dr`: *Destroy.* Restore the soft-deleted object at the chosen generation.

    ```sh
    gcloud storage restore gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION>
    ```

    Expected: The object is restored without an error.

12. `google_storage_bucket.assets_dr`: *Destroy.* Overwritten object, or one deleted while versioning was on: copy the good generation to the object's own name.

    ```sh
    gcloud storage cp gs://<BUCKET_NAME>/<OBJECT_NAME>#<GENERATION> gs://<BUCKET_NAME>/<OBJECT_NAME>
    ```

    Expected: The copy completes without an error.

13. `google_storage_bucket.assets_dr`: *Read.* Check the object: size, generation and update time.

    ```sh
    gcloud storage objects describe gs://<BUCKET_NAME>/<OBJECT_NAME>
    ```

    Expected: The size, generation and update time of the object you brought back.

14. `google_storage_bucket.assets_dr`: *Read.* Terraform: expect no changes. A diff on versioning or soft delete means the code and the bucket disagree, and the next recovery may not work.

    ```sh
    terraform -chdir=envs/prod plan -target=google_storage_bucket.assets_dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_storage_bucket.assets`: A restore only adds a generation. To undo it, copy the previous generation back the same way.

2. `google_storage_bucket.assets_dr`: A restore only adds a generation. To undo it, copy the previous generation back the same way.
