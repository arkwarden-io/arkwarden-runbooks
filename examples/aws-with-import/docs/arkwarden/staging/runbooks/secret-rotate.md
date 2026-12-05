# Rotate a secret

Write a new secret version, move consumers to it, and keep the old version until they have.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `aws_secretsmanager_secret.api_key`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CURRENT_VERSION_ID>` | The version that is current now, from the version list. |
| `<NEW_SECRET_FILE>` | Path of a file, readable only by you, that holds the new secret value. Delete it afterwards. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<SECRET_ID>` | Name of the secret; on AWS its ARN works too. |

## Steps

1. `aws_secretsmanager_secret.api_key`: Record the current version and its stages. Note RotationEnabled.

   ```sh
   aws secretsmanager describe-secret --region eu-west-1 --secret-id <SECRET_ID> --query "{rotation:RotationEnabled,lastRotated:LastRotatedDate,versions:VersionIdsToStages}"
   ```

2. `aws_secretsmanager_secret.api_key`: If rotation is enabled, rotate now. The rotation function must be healthy: check its last run first.

   ```sh
   aws secretsmanager rotate-secret --region eu-west-1 --secret-id <SECRET_ID>
   ```

3. `aws_secretsmanager_secret.api_key`: If rotation is not set up, write the new value from a file. The value stays out of the shell history.

   ```sh
   aws secretsmanager put-secret-value --region eu-west-1 --secret-id <SECRET_ID> --secret-string file://<NEW_SECRET_FILE>
   ```

4. `aws_secretsmanager_secret.api_key`: Check the new version holds AWSCURRENT and the old one holds AWSPREVIOUS.

   ```sh
   aws secretsmanager list-secret-version-ids --region eu-west-1 --secret-id <SECRET_ID>
   ```

5. `aws_secretsmanager_secret.api_key`: Restart or refresh every consumer that caches the value, then check it authenticates with the new one.

6. `aws_secretsmanager_secret.api_key`: Terraform: expect no changes on the secret. If the code also manages a version of it, it must ignore the secret string, or the next apply reverts the rotation.

   ```sh
   terraform -chdir=envs/staging plan -target=aws_secretsmanager_secret.api_key
   ```

7. `aws_secretsmanager_secret.api_key`: Rollback: move AWSCURRENT back to the previous version.

   ```sh
   aws secretsmanager update-secret-version-stage --region eu-west-1 --secret-id <SECRET_ID> --version-stage AWSCURRENT --move-to-version-id <PREVIOUS_VERSION_ID> --remove-from-version-id <CURRENT_VERSION_ID>
   ```
