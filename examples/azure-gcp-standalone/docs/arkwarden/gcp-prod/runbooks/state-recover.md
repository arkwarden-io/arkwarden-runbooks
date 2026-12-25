# Recover Terraform state

Bring back state that is locked, damaged or lost. Stop every plan and apply first. Copy the state before changing it, and finish with a plan that shows no change.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

Every resource of this environment (10): the catalogue lists them.

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None for running services. No plan or apply may run until the last step, and a wrong state version makes the next apply change or delete real resources.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Download the providers from their registry; read and write the state; read the root module's resources through its providers; remove the lock on the state
- Google Cloud: `storage.buckets.get`, `storage.objects.create`, `storage.objects.delete`, `storage.objects.get`, `storage.objects.list`, `storage.objects.restore`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<LOCK_ID>` | The ID under Lock Info in the error message. |
| `<STATE_BUCKET>` | Bucket of the backend, from the backend block of the root module. |
| `<STATE_COPY_FILE>` | New file for the copy of the current state. State holds secrets: keep it out of the repository and delete it afterwards. |
| `<STATE_PREFIX>` | The prefix in the backend block. |
| `<STATE_VERSION_FILE>` | New file for the older state version. State holds secrets: delete it afterwards. |
| `<STATE_VERSION_ID>` | The version to bring back, from the version list. |
| `<STATE_WORKSPACE>` | Name of the workspace, as the workspace step prints it. |

## Steps

1. Root module `envs/gcp-prod`. It uses the `gcs` backend. Stop the pipelines and tell everyone who applies it to wait.

2. *Read.* Read the workspace in use. Each workspace has its own state.

   ```sh
   terraform -chdir=envs/gcp-prod workspace show
   ```

   Expected: One workspace name is printed, such as default.

3. *Read.* Initialise. An error here is often the clue: access, a lock, a checksum or a missing object.

   ```sh
   terraform -chdir=envs/gcp-prod init
   ```

   Expected: "Terraform has been successfully initialized" is printed.

4. *Destroy.* Locked: the error shows Lock Info with an ID and who holds it. Make sure that run has stopped. Then release the lock. This cannot be undone.

   ```sh
   terraform -chdir=envs/gcp-prod force-unlock <LOCK_ID>
   ```

   Expected: Terraform asks you to type yes, then reports that the state has been unlocked.

5. *Read.* If it was only locked, stop when this plan exits 0. Exit code 2 means there are changes to read.

   ```sh
   terraform -chdir=envs/gcp-prod plan -detailed-exitcode
   ```

   Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

6. *Read.* Check that versioning or soft delete is on for the state bucket.

   ```sh
   gcloud storage buckets describe gs://<STATE_BUCKET> --format="yaml(versioning_enabled,soft_delete_policy)"
   ```

   Expected: versioning_enabled is true or a soft delete policy is shown.

7. *Read.* Back up the current state object, even a damaged one.

   ```sh
   gcloud storage cp gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate <STATE_COPY_FILE>
   ```

   Expected: The copy completes without an error.

8. *Read.* List the versions. The number after # is the version.

   ```sh
   gcloud storage ls --all-versions gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate
   ```

   Expected: One line per version, each ending in # and its generation.

9. *Read.* Deleted object with no earlier version listed: list the soft-deleted ones.

   ```sh
   gcloud storage ls --soft-deleted gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate
   ```

   Expected: The soft-deleted versions with their generations.

10. *Destroy.* Restore a soft-deleted version at the chosen number.

    ```sh
    gcloud storage restore gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate#<STATE_VERSION_ID>
    ```

    Expected: The object is restored without an error.

11. *Read.* Download the last good version and read it: serial, lineage and the resources it holds.

    ```sh
    gcloud storage cp gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate#<STATE_VERSION_ID> <STATE_VERSION_FILE>
    ```

    Expected: The copy completes without an error.

12. *Destroy.* Restore: upload that version as the live object. It overwrites the state.

    ```sh
    gcloud storage cp <STATE_VERSION_FILE> gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate
    ```

    Expected: The copy completes without an error.

13. *Read.* Check what the state now holds. It should list `google_kms_crypto_key.data` and the other resources of this root module.

    ```sh
    terraform -chdir=envs/gcp-prod state list
    ```

    Expected: One address per line.

14. `google_kms_crypto_key.data`: *Change.* Anything missing was created after that version. Import each one, as here for this resource. `<IMPORT_ID>` is its identifier in the cloud.

    ```sh
    terraform -chdir=envs/gcp-prod import google_kms_crypto_key.data <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

15. No usable version at all: import every resource of the root module this way. The catalogue says what to look for.

16. *Read.* Plan. Recovery is complete only when this exits 0: no change. Do not apply while it shows a create for something that exists.

    ```sh
    terraform -chdir=envs/gcp-prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

17. Delete the state files you downloaded. They hold secrets. Then start the pipelines again.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. *Destroy.* Upload the copy you took before the restore. It overwrites the current state.

   ```sh
   gcloud storage cp <STATE_COPY_FILE> gs://<STATE_BUCKET>/<STATE_PREFIX>/<STATE_WORKSPACE>.tfstate
   ```

   Expected: The copy completes without an error.
