# Rotate a secret

Write a new secret version, move consumers to it, and keep the old version until they have.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.api_key.aws_secretsmanager_secret.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CURRENT_VERSION_ID>` | The version that is current now, from the version list. |
| `<NEW_SECRET_FILE>` | Path of a file, readable only by you, that holds the new secret value. Delete it afterwards. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<SECRET_ID>` | Name of the secret; on AWS its ARN works too. |

## Steps

1. `module.api_key.aws_secretsmanager_secret.this`: Record the current version and its stages. Note RotationEnabled.

   ```sh
   aws secretsmanager describe-secret --region <REGION> --secret-id <SECRET_ID> --query "{rotation:RotationEnabled,lastRotated:LastRotatedDate,versions:VersionIdsToStages}"
   ```

2. `module.api_key.aws_secretsmanager_secret.this`: If rotation is enabled, rotate now. The rotation function must be healthy: check its last run first.

   ```sh
   aws secretsmanager rotate-secret --region <REGION> --secret-id <SECRET_ID>
   ```

3. `module.api_key.aws_secretsmanager_secret.this`: If rotation is not set up, write the new value from a file. The value stays out of the shell history.

   ```sh
   aws secretsmanager put-secret-value --region <REGION> --secret-id <SECRET_ID> --secret-string file://<NEW_SECRET_FILE>
   ```

4. `module.api_key.aws_secretsmanager_secret.this`: Check the new version holds AWSCURRENT and the old one holds AWSPREVIOUS.

   ```sh
   aws secretsmanager list-secret-version-ids --region <REGION> --secret-id <SECRET_ID>
   ```

5. `module.api_key.aws_secretsmanager_secret.this`: Restart or refresh every consumer that caches the value, then check it authenticates with the new one.

6. `module.api_key.aws_secretsmanager_secret.this`: Terraform: expect no changes on the secret. If the code also manages a version of it, it must ignore the secret string, or the next apply reverts the rotation.

   ```sh
   terraform -chdir=envs/prod plan -target=module.api_key.aws_secretsmanager_secret.this
   ```

7. `module.api_key.aws_secretsmanager_secret.this`: Rollback: move AWSCURRENT back to the previous version.

   ```sh
   aws secretsmanager update-secret-version-stage --region <REGION> --secret-id <SECRET_ID> --version-stage AWSCURRENT --move-to-version-id <PREVIOUS_VERSION_ID> --remove-from-version-id <CURRENT_VERSION_ID>
   ```
