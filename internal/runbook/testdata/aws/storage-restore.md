# Restore objects in storage

Bring back deleted or overwritten objects from versions or soft delete. Restores add data; they do not remove any.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `aws_s3_bucket.assets`
- `aws_s3_bucket.logs["audit"]`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BUCKET_NAME>` | Name of the bucket. |
| `<DELETE_MARKER_VERSION_ID>` | Version ID of the delete marker, from the DeleteMarkers list, never the ID of an object version: delete-object with --version-id deletes that version permanently. |
| `<OBJECT_KEY>` | Key of the object to restore. |
| `<OBJECT_KEY_PREFIX>` | Key prefix of the objects to look for. |
| `<VERSION_ID>` | Version ID of the object version to bring back, from the version list. |

## Steps

1. `aws_s3_bucket.assets`: Check that versioning is Enabled. If it is not, deleted and overwritten objects cannot be recovered from the bucket.

   ```sh
   aws s3api get-bucket-versioning --region eu-west-1 --bucket <BUCKET_NAME>
   ```

2. `aws_s3_bucket.assets`: List the versions and delete markers of the affected keys.

   ```sh
   aws s3api list-object-versions --region eu-west-1 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX>
   ```

3. `aws_s3_bucket.assets`: Deleted object: list its delete markers. The one to remove has your exact Key and IsLatest true. If the key has no delete marker, the object was overwritten, not deleted: use the copy step instead.

   ```sh
   aws s3api list-object-versions --region eu-west-1 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX> --query "DeleteMarkers[].[Key,VersionId,IsLatest,LastModified]" --output table
   ```

4. `aws_s3_bucket.assets`: Deleted object: remove its delete marker, and the previous version is current again. WARNING: delete-object with --version-id deletes that version permanently, with no way back. Use only the VersionId of a delete marker from the list above; the ID of an object version destroys that data.

   ```sh
   aws s3api delete-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --version-id <DELETE_MARKER_VERSION_ID>
   ```

5. `aws_s3_bucket.assets`: Overwritten object: copy the good version over the current one. Copies above 5 GiB need a multipart copy.

   ```sh
   aws s3api copy-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --copy-source '<BUCKET_NAME>/<OBJECT_KEY>?versionId=<VERSION_ID>'
   ```

6. `aws_s3_bucket.assets`: Check the object: size, ETag and last modified.

   ```sh
   aws s3api head-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY>
   ```

7. `aws_s3_bucket.assets`: Terraform: expect no changes. A diff on versioning or lifecycle means the code and the bucket disagree, and the next recovery may not work.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_s3_bucket.assets
   ```

8. `aws_s3_bucket.assets`: Rollback: a restore only adds a version. To undo it, copy the previous version back the same way. Do not delete versions to "clean up" during an incident.

9. `aws_s3_bucket.logs["audit"]`: Check that versioning is Enabled. If it is not, deleted and overwritten objects cannot be recovered from the bucket.

   ```sh
   aws s3api get-bucket-versioning --region eu-west-1 --bucket <BUCKET_NAME>
   ```

10. `aws_s3_bucket.logs["audit"]`: List the versions and delete markers of the affected keys.

    ```sh
    aws s3api list-object-versions --region eu-west-1 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX>
    ```

11. `aws_s3_bucket.logs["audit"]`: Deleted object: list its delete markers. The one to remove has your exact Key and IsLatest true. If the key has no delete marker, the object was overwritten, not deleted: use the copy step instead.

    ```sh
    aws s3api list-object-versions --region eu-west-1 --bucket <BUCKET_NAME> --prefix <OBJECT_KEY_PREFIX> --query "DeleteMarkers[].[Key,VersionId,IsLatest,LastModified]" --output table
    ```

12. `aws_s3_bucket.logs["audit"]`: Deleted object: remove its delete marker, and the previous version is current again. WARNING: delete-object with --version-id deletes that version permanently, with no way back. Use only the VersionId of a delete marker from the list above; the ID of an object version destroys that data.

    ```sh
    aws s3api delete-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --version-id <DELETE_MARKER_VERSION_ID>
    ```

13. `aws_s3_bucket.logs["audit"]`: Overwritten object: copy the good version over the current one. Copies above 5 GiB need a multipart copy.

    ```sh
    aws s3api copy-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --copy-source '<BUCKET_NAME>/<OBJECT_KEY>?versionId=<VERSION_ID>'
    ```

14. `aws_s3_bucket.logs["audit"]`: Check the object: size, ETag and last modified.

    ```sh
    aws s3api head-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY>
    ```

15. `aws_s3_bucket.logs["audit"]`: Terraform: expect no changes. A diff on versioning or lifecycle means the code and the bucket disagree, and the next recovery may not work.

    ```sh
    terraform -chdir=envs/prod plan -target='aws_s3_bucket.logs["audit"]'
    ```

16. `aws_s3_bucket.logs["audit"]`: Rollback: a restore only adds a version. To undo it, copy the previous version back the same way. Do not delete versions to "clean up" during an incident.
