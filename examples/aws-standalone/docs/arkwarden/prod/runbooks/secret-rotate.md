# Rotate a secret

Write a new secret version, move consumers to it, and keep the old version until they have.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.api_key.aws_secretsmanager_secret.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: A consumer that still holds the old value can fail to authenticate until it is restarted or refreshed.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- AWS: `lambda:InvokeFunction` (on the rotation function), `secretsmanager:DescribeSecret`, `secretsmanager:ListSecretVersionIds`, `secretsmanager:PutSecretValue`, `secretsmanager:RotateSecret`, `secretsmanager:UpdateSecretVersionStage`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CURRENT_VERSION_ID>` | The version that is current now, from the version list. |
| `<NEW_SECRET_FILE>` | Path of a file, readable only by you, that holds the new secret value. Delete it afterwards. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<SECRET_ID>` | Name of the secret; on AWS its ARN works too. |

## Steps

1. `module.api_key.aws_secretsmanager_secret.this`: *Read.* Record the current version and its stages. Note RotationEnabled.

   ```sh
   aws secretsmanager describe-secret --region <REGION> --secret-id <SECRET_ID> --query "{rotation:RotationEnabled,lastRotated:LastRotatedDate,versions:VersionIdsToStages}"
   ```

   Expected: Whether rotation is enabled, when it last ran and which version holds AWSCURRENT.

2. `module.api_key.aws_secretsmanager_secret.this`: *Change.* If rotation is enabled, rotate now. The rotation function must be healthy: check its last run first.

   ```sh
   aws secretsmanager rotate-secret --region <REGION> --secret-id <SECRET_ID>
   ```

   Expected: The secret's ARN and a new version id are returned.

3. `module.api_key.aws_secretsmanager_secret.this`: *Change.* If rotation is not set up, write the new value from a file, which keeps it out of the shell history. It replaces the current value for every consumer.

   ```sh
   aws secretsmanager put-secret-value --region <REGION> --secret-id <SECRET_ID> --secret-string file://<NEW_SECRET_FILE>
   ```

   Expected: A new version id is returned with the stage AWSCURRENT.

4. `module.api_key.aws_secretsmanager_secret.this`: *Read.* Check the new version holds AWSCURRENT and the old one holds AWSPREVIOUS. A rotation runs in the background: repeat until no other version holds AWSPENDING.

   ```sh
   aws secretsmanager list-secret-version-ids --region <REGION> --secret-id <SECRET_ID>
   ```

   Expected: The new version holds AWSCURRENT and the old one AWSPREVIOUS.

5. `module.api_key.aws_secretsmanager_secret.this`: Restart or refresh every consumer that caches the value, then check it authenticates with the new one.

6. `module.api_key.aws_secretsmanager_secret.this`: *Read.* Terraform: expect no changes on the secret. If the code also manages a version of it, it must ignore the secret string, or the next apply reverts the rotation.

   ```sh
   terraform -chdir=envs/prod plan -target=module.api_key.aws_secretsmanager_secret.this
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.api_key.aws_secretsmanager_secret.this`: *Change.* Move AWSCURRENT back to the previous version. This gives readers the old value, but does not set it back where it is used: if a password or key was already changed at the other end, set the old one there too, or add a new value instead.

   ```sh
   aws secretsmanager update-secret-version-stage --region <REGION> --secret-id <SECRET_ID> --version-stage AWSCURRENT --move-to-version-id <PREVIOUS_VERSION_ID> --remove-from-version-id <CURRENT_VERSION_ID>
   ```

   Expected: The command returns the secret's ARN, and AWSCURRENT is back on the previous version.
