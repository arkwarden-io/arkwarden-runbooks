# Recover Terraform state

Bring back state that is locked, damaged or lost. Stop every plan and apply first. Copy the state before changing it, and finish with a plan that shows no change.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

Every resource of this environment (37): the catalogue lists them.

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None for running services. No plan or apply may run until the last step, and a wrong state version makes the next apply change or delete real resources.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Download the providers from their registry; read and write the state; read the root module's resources through its providers; remove the lock on the state
- AWS: `dynamodb:GetItem`, `dynamodb:PutItem`, `s3:GetBucketVersioning`, `s3:GetObjectVersion`, `s3:GetObject`, `s3:ListBucketVersions`, `s3:PutObject`
- This machine: Read and write files in the root module directory

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<IMPORT_ID>` | The ID the provider's Import section documents for this resource type. |
| `<LOCK_ID>` | The ID under Lock Info in the error message. |
| `<LOCK_TABLE>` | DynamoDB table the backend uses for locking. |
| `<STATE_BUCKET>` | Bucket of the backend, from the backend block of the root module. |
| `<STATE_COPY_FILE>` | New file for the copy of the current state. State holds secrets: keep it out of the repository and delete it afterwards. |
| `<STATE_DIGEST>` | The checksum the error message gives. When rolling back, the one you recorded. |
| `<STATE_KEY>` | Path of the state object: the key in the backend block. In a workspace other than default, the s3 backend puts `env:/<workspace>/` before it (unless `workspace_key_prefix` says otherwise) and the azurerm backend adds `env:<workspace>` after it. |
| `<STATE_REGION>` | Region of the state bucket, from the backend block. |
| `<STATE_VERSION_FILE>` | New file for the older state version. State holds secrets: delete it afterwards. |
| `<STATE_VERSION_ID>` | The version to bring back, from the version list. |

## Steps

1. Root module `envs/hcp`. Its state is in HCP Terraform or Terraform Enterprise. Stop the pipelines and tell everyone who applies it to wait.

2. *Read.* Read the workspace in use. Each workspace has its own state.

   ```sh
   terraform -chdir=envs/hcp workspace show
   ```

   Expected: One workspace name is printed, such as default.

3. *Read.* Initialise. An error here is often the clue: access, a lock, a checksum or a missing object.

   ```sh
   terraform -chdir=envs/hcp init
   ```

   Expected: "Terraform has been successfully initialized" is printed.

4. *Destroy.* Locked: the error shows Lock Info with an ID and who holds it. Make sure that run has stopped. Then release the lock. This cannot be undone.

   ```sh
   terraform -chdir=envs/hcp force-unlock <LOCK_ID>
   ```

   Expected: Terraform asks you to type yes, then reports that the state has been unlocked.

5. *Read.* If it was only locked, stop when this plan exits 0. Exit code 2 means there are changes to read.

   ```sh
   terraform -chdir=envs/hcp plan -detailed-exitcode
   ```

   Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

6. *Read.* Back up the current state. If this fails, download the version you want from the workspace's States page.

   ```sh
   terraform -chdir=envs/hcp state pull > <STATE_COPY_FILE>
   ```

   Expected: The command ends without an error and the file holds JSON with a serial and a lineage.

7. In HCP Terraform, lock the workspace. Open its States page and find the last good version.

8. Restore that version with the rollback option of its Advanced toggle. It makes a new state version from the old one and keeps the history. It needs permission to manage state. Without that option, download the version and push it with the command below.

9. *Destroy.* Push the downloaded version only when the rollback option is not there. -force skips the serial and lineage checks, so check the file first.

   ```sh
   terraform -chdir=envs/hcp state push -force <STATE_VERSION_FILE>
   ```

   Expected: The command returns with no error.

10. Unlock the workspace.

11. *Read.* Check what the state now holds. It should list `aws_vpc.hcp` and the other resources of this root module.

    ```sh
    terraform -chdir=envs/hcp state list
    ```

    Expected: One address per line.

12. `aws_vpc.hcp`: *Change.* Anything missing was created after that version. Import each one, as here for this resource. `<IMPORT_ID>` is its identifier in the cloud.

    ```sh
    terraform -chdir=envs/hcp import aws_vpc.hcp <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

13. No usable version at all: import every resource of the root module this way. The catalogue says what to look for.

14. *Read.* Plan. Recovery is complete only when this exits 0: no change. Do not apply while it shows a create for something that exists.

    ```sh
    terraform -chdir=envs/hcp plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

15. Delete the state files you downloaded. They hold secrets. Then start the pipelines again.

16. Root module `envs/local`. The code configures no backend, so the state is a local file in that directory. If a wrapper such as Terragrunt sets the backend, use the steps for that backend instead. Stop the pipelines and tell everyone who applies it to wait.

17. *Read.* Read the workspace in use. Each workspace has its own state.

    ```sh
    terraform -chdir=envs/local workspace show
    ```

    Expected: One workspace name is printed, such as default.

18. *Read.* Initialise. An error here is often the clue: access, a lock, a checksum or a missing object.

    ```sh
    terraform -chdir=envs/local init
    ```

    Expected: "Terraform has been successfully initialized" is printed.

19. *Destroy.* Locked: the error shows Lock Info with an ID and who holds it. Make sure that run has stopped. Then release the lock. This cannot be undone.

    ```sh
    terraform -chdir=envs/local force-unlock <LOCK_ID>
    ```

    Expected: Terraform asks you to type yes, then reports that the state has been unlocked.

20. *Read.* If it was only locked, stop when this plan exits 0. Exit code 2 means there are changes to read.

    ```sh
    terraform -chdir=envs/local plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

21. *Read.* Back up the current state file.

    ```sh
    cp envs/local/terraform.tfstate <STATE_COPY_FILE>
    ```

    Expected: The command returns with no output.

22. *Destroy.* Restore the backup Terraform wrote before its last change. Read it first, and go on only when the copy above exists. A workspace other than default keeps both files under `terraform.tfstate.d/`.

    ```sh
    cp envs/local/terraform.tfstate.backup envs/local/terraform.tfstate
    ```

    Expected: The command returns with no output.

23. *Read.* Check what the state now holds. It should list `aws_vpc.local` and the other resources of this root module.

    ```sh
    terraform -chdir=envs/local state list
    ```

    Expected: One address per line.

24. `aws_vpc.local`: *Change.* Anything missing was created after that version. Import each one, as here for this resource. `<IMPORT_ID>` is its identifier in the cloud.

    ```sh
    terraform -chdir=envs/local import aws_vpc.local <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

25. No usable version at all: import every resource of the root module this way. The catalogue says what to look for.

26. *Read.* Plan. Recovery is complete only when this exits 0: no change. Do not apply while it shows a create for something that exists.

    ```sh
    terraform -chdir=envs/local plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

27. Delete the state files you downloaded. They hold secrets. Then start the pipelines again.

28. Root module `envs/prod`. It uses the `s3` backend. Stop the pipelines and tell everyone who applies it to wait.

29. *Read.* Read the workspace in use. Each workspace has its own state.

    ```sh
    terraform -chdir=envs/prod workspace show
    ```

    Expected: One workspace name is printed, such as default.

30. *Read.* Initialise. An error here is often the clue: access, a lock, a checksum or a missing object.

    ```sh
    terraform -chdir=envs/prod init
    ```

    Expected: "Terraform has been successfully initialized" is printed.

31. *Destroy.* Locked: the error shows Lock Info with an ID and who holds it. Make sure that run has stopped. Then release the lock. This cannot be undone.

    ```sh
    terraform -chdir=envs/prod force-unlock <LOCK_ID>
    ```

    Expected: Terraform asks you to type yes, then reports that the state has been unlocked.

32. *Read.* If it was only locked, stop when this plan exits 0. Exit code 2 means there are changes to read.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

33. *Read.* Check that versioning is Enabled on the state bucket. Without it there is no earlier version to go back to.

    ```sh
    aws s3api get-bucket-versioning --region <STATE_REGION> --bucket <STATE_BUCKET>
    ```

    Expected: The status is Enabled.

34. *Read.* Back up the current state object, even a damaged one.

    ```sh
    aws s3api get-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> <STATE_COPY_FILE>
    ```

    Expected: The object's details are printed and the file is written.

35. *Read.* List the versions. Note the VersionId of the current one and of the last good one.

    ```sh
    aws s3api list-object-versions --region <STATE_REGION> --bucket <STATE_BUCKET> --prefix <STATE_KEY>
    ```

    Expected: The versions and delete markers of the key, with their times.

36. Deleted object: the latest entry is a delete marker. Upload the last good version with the steps below; the marker does no harm.

37. *Read.* Download the last good version and read it: serial, lineage and the resources it holds.

    ```sh
    aws s3api get-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> --version-id <STATE_VERSION_ID> <STATE_VERSION_FILE>
    ```

    Expected: The object's details are printed and the file is written.

38. *Destroy.* Restore: upload that version as the newest one. It overwrites the current state; the earlier versions stay.

    ```sh
    aws s3api put-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> --body <STATE_VERSION_FILE>
    ```

    Expected: An ETag and a new VersionId are returned.

39. *Read.* If the backend locks with a DynamoDB table and init reports a checksum mismatch, record the stored digest.

    ```sh
    aws dynamodb get-item --region <STATE_REGION> --table-name <LOCK_TABLE> --key '{"LockID":{"S":"<STATE_BUCKET>/<STATE_KEY>-md5"}}'
    ```

    Expected: The item with its Digest is printed. Keep it: it is what you put back if this goes wrong.

40. *Destroy.* Then write the checksum from the error message. It overwrites the digest you recorded.

    ```sh
    aws dynamodb put-item --region <STATE_REGION> --table-name <LOCK_TABLE> --item '{"LockID":{"S":"<STATE_BUCKET>/<STATE_KEY>-md5"},"Digest":{"S":"<STATE_DIGEST>"}}'
    ```

    Expected: The command returns with no output.

41. *Read.* Check what the state now holds. It should list `aws_acm_certificate.site` and the other resources of this root module.

    ```sh
    terraform -chdir=envs/prod state list
    ```

    Expected: One address per line.

42. `aws_acm_certificate.site`: *Change.* Anything missing was created after that version. Import each one, as here for this resource. `<IMPORT_ID>` is its identifier in the cloud.

    ```sh
    terraform -chdir=envs/prod import aws_acm_certificate.site <IMPORT_ID>
    ```

    Expected: Terraform reports "Import successful".

43. No usable version at all: import every resource of the root module this way. The catalogue says what to look for.

44. *Read.* Plan. Recovery is complete only when this exits 0: no change. Do not apply while it shows a create for something that exists.

    ```sh
    terraform -chdir=envs/prod plan -detailed-exitcode
    ```

    Expected: Exit code 0 means no changes, 2 means there is a diff to read, and 1 means the plan failed.

45. Delete the state files you downloaded. They hold secrets. Then start the pipelines again.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. Use the same option on the version that was current before. Its number is on the States page.

2. *Destroy.* Put the copy back. It overwrites the state file.

   ```sh
   cp <STATE_COPY_FILE> envs/local/terraform.tfstate
   ```

   Expected: The command returns with no output.

3. *Destroy.* Upload the copy you took before the restore. It overwrites the current state.

   ```sh
   aws s3api put-object --region <STATE_REGION> --bucket <STATE_BUCKET> --key <STATE_KEY> --body <STATE_COPY_FILE>
   ```

   Expected: An ETag and a new VersionId are returned.

4. *Destroy.* If you changed the digest, this overwrites it with the one you recorded, given as `<STATE_DIGEST>`.

   ```sh
   aws dynamodb put-item --region <STATE_REGION> --table-name <LOCK_TABLE> --item '{"LockID":{"S":"<STATE_BUCKET>/<STATE_KEY>-md5"},"Digest":{"S":"<STATE_DIGEST>"}}'
   ```

   Expected: The command returns with no output.
