# Rotate an encryption key

Create a new key version. Existing data stays readable with the old version.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.kms.aws_kms_key.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None expected: old versions keep decrypting. A consumer that names a key version needs the new one.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- AWS: `kms:DisableKeyRotation`, `kms:EnableKeyRotation`, `kms:GetKeyRotationStatus`, `kms:ListKeyRotations`, `kms:RotateKeyOnDemand`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KMS_KEY_ID>` | Key ID, key ARN or alias of the KMS key. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |

## Steps

1. `module.kms.aws_kms_key.this`: *Read.* Check whether automatic rotation is on. It applies to symmetric encryption keys only.

   ```sh
   aws kms get-key-rotation-status --region <REGION> --key-id <KMS_KEY_ID>
   ```

   Expected: KeyRotationEnabled is shown as true or false.

2. `module.kms.aws_kms_key.this`: *Change.* If it is off, turn it on, and set it in the code too.

   ```sh
   aws kms enable-key-rotation --region <REGION> --key-id <KMS_KEY_ID>
   ```

   Expected: The command returns with no output.

3. `module.kms.aws_kms_key.this`: *Change.* Rotate now.

   ```sh
   aws kms rotate-key-on-demand --region <REGION> --key-id <KMS_KEY_ID>
   ```

   Expected: The key id is returned.

4. `module.kms.aws_kms_key.this`: *Read.* Check the new rotation is listed.

   ```sh
   aws kms list-key-rotations --region <REGION> --key-id <KMS_KEY_ID>
   ```

   Expected: A rotation with today's date is listed. It can take a few minutes.

5. `module.kms.aws_kms_key.this`: The key ID and ARN do not change and old ciphertext still decrypts: no consumer needs a change.

6. `module.kms.aws_kms_key.this`: *Read.* Terraform: expect no changes. A diff on key rotation means the code disagrees with the key: set it in the code.

   ```sh
   terraform -chdir=envs/prod plan -target=module.kms.aws_kms_key.this
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.kms.aws_kms_key.this`: *Change.* A rotation cannot be undone, and nothing breaks if it stays. To stop automatic rotation, turn it off and set it in the code.

   ```sh
   aws kms disable-key-rotation --region <REGION> --key-id <KMS_KEY_ID>
   ```

   Expected: The command returns with no output.
