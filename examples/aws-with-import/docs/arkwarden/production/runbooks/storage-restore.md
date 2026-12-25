# Restore objects in storage

Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_s3_bucket.assets`
- `aws_s3_bucket.assets_dr`

## Before you start

- Owner: payments-platform
- Escalation: On-call engineer (https://example.com/oncall), then Head of platform (platform-lead@example.com)
- Last tested: see the recovery targets below
- Service impact: None for the application's other data. The restored objects change under anything that reads them.

### Recovery targets

| Resource | RTO | RPO | Last tested |
| --- | --- | --- | --- |
| `aws_s3_bucket.assets` | 1h | 0 | 2026-10-05, passed |
| `aws_s3_bucket.assets_dr` | Not recorded | Not recorded | Not recorded |

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- AWS: `s3:DeleteObjectVersion`, `s3:GetBucketVersioning`, `s3:GetObjectVersion`, `s3:GetObject`, `s3:ListBucketVersions`, `s3:PutObject`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<DELETE_MARKER_VERSION_ID>` | Version ID of the delete marker, from the DeleteMarkers list, never the ID of an object version: delete-object with --version-id deletes that version permanently. |
| `<OBJECT_KEY>` | Key of the object to restore. |
| `<OBJECT_KEY_PREFIX>` | Key prefix of the objects to look for. |
| `<VERSION_ID>` | Version ID of the object version to bring back, from the version list. |

## Steps

1. `aws_s3_bucket.assets`: *Read.* Check that versioning is Enabled. If it is not, deleted and overwritten objects cannot be recovered from the bucket.

   ```sh
   aws s3api get-bucket-versioning --region eu-west-2 --bucket <BUCKET_NAME>
   ```

   Expected: The status is Enabled.

2. `aws_s3_bucket.assets`: *Read.* List the versions and delete markers of the affected keys.

   ```sh
   aws s3api list-object-versions --region eu-west-2 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX>
   ```

   Expected: The versions and delete markers of the matching keys, with their times.

3. `aws_s3_bucket.assets`: *Read.* Deleted object: list its delete markers. The one to remove has your exact Key and IsLatest true. If the key has no delete marker, the object was overwritten, not deleted: use the copy step instead.

   ```sh
   aws s3api list-object-versions --region eu-west-2 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX> --query "DeleteMarkers[].[Key,VersionId,IsLatest,LastModified]" --output table
   ```

   Expected: A table of delete markers. No output means there is no delete marker under that prefix.

4. `aws_s3_bucket.assets`: *Destroy.* Deleted object: remove its delete marker, and the previous version is current again. WARNING: delete-object with --version-id deletes that version permanently, with no way back. Use only the VersionId of a delete marker from the list above; the ID of an object version destroys that data.

   ```sh
   aws s3api delete-object --region eu-west-2 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --version-id <DELETE_MARKER_VERSION_ID>
   ```

   Expected: The output shows DeleteMarker true.

5. `aws_s3_bucket.assets`: *Destroy.* Overwritten object: copy the good version over the current one. Percent-encode spaces and special characters of the key in --copy-source. Copies above 5 GiB need a multipart copy.

   ```sh
   aws s3api copy-object --region eu-west-2 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --copy-source '<BUCKET_NAME>/<OBJECT_KEY>?versionId=<VERSION_ID>'
   ```

   Expected: A CopyObjectResult with a new ETag.

6. `aws_s3_bucket.assets`: *Read.* Check the object: size, ETag and last modified.

   ```sh
   aws s3api head-object --region eu-west-2 --bucket <BUCKET_NAME> --key <OBJECT_KEY>
   ```

   Expected: The size and time of the version you brought back.

7. `aws_s3_bucket.assets`: *Read.* Terraform: expect no changes. A diff on versioning or lifecycle means the code and the bucket disagree, and the next recovery may not work.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_s3_bucket.assets
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

8. `aws_s3_bucket.assets_dr`: *Read.* Check that versioning is Enabled. If it is not, deleted and overwritten objects cannot be recovered from the bucket.

   ```sh
   aws s3api get-bucket-versioning --region eu-west-1 --bucket <BUCKET_NAME>
   ```

   Expected: The status is Enabled.

9. `aws_s3_bucket.assets_dr`: *Read.* List the versions and delete markers of the affected keys.

   ```sh
   aws s3api list-object-versions --region eu-west-1 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX>
   ```

   Expected: The versions and delete markers of the matching keys, with their times.

10. `aws_s3_bucket.assets_dr`: *Read.* Deleted object: list its delete markers. The one to remove has your exact Key and IsLatest true. If the key has no delete marker, the object was overwritten, not deleted: use the copy step instead.

    ```sh
    aws s3api list-object-versions --region eu-west-1 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX> --query "DeleteMarkers[].[Key,VersionId,IsLatest,LastModified]" --output table
    ```

    Expected: A table of delete markers. No output means there is no delete marker under that prefix.

11. `aws_s3_bucket.assets_dr`: *Destroy.* Deleted object: remove its delete marker, and the previous version is current again. WARNING: delete-object with --version-id deletes that version permanently, with no way back. Use only the VersionId of a delete marker from the list above; the ID of an object version destroys that data.

    ```sh
    aws s3api delete-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --version-id <DELETE_MARKER_VERSION_ID>
    ```

    Expected: The output shows DeleteMarker true.

12. `aws_s3_bucket.assets_dr`: *Destroy.* Overwritten object: copy the good version over the current one. Percent-encode spaces and special characters of the key in --copy-source. Copies above 5 GiB need a multipart copy.

    ```sh
    aws s3api copy-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --copy-source '<BUCKET_NAME>/<OBJECT_KEY>?versionId=<VERSION_ID>'
    ```

    Expected: A CopyObjectResult with a new ETag.

13. `aws_s3_bucket.assets_dr`: *Read.* Check the object: size, ETag and last modified.

    ```sh
    aws s3api head-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY>
    ```

    Expected: The size and time of the version you brought back.

14. `aws_s3_bucket.assets_dr`: *Read.* Terraform: expect no changes. A diff on versioning or lifecycle means the code and the bucket disagree, and the next recovery may not work.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_s3_bucket.assets_dr
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_s3_bucket.assets`: A restore only adds a version. To undo it, copy the previous version back the same way. Do not delete versions to "clean up" during an incident.

2. `aws_s3_bucket.assets_dr`: A restore only adds a version. To undo it, copy the previous version back the same way. Do not delete versions to "clean up" during an incident.
