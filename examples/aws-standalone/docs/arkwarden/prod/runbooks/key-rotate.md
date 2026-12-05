# Rotate an encryption key

Create a new key version. Existing data stays readable with the old version.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.kms.aws_kms_key.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KMS_KEY_ID>` | Key ID, key ARN or alias of the KMS key. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |

## Steps

1. `module.kms.aws_kms_key.this`: Check whether automatic rotation is on. It applies to symmetric encryption keys only.

   ```sh
   aws kms get-key-rotation-status --region <REGION> --key-id <KMS_KEY_ID>
   ```

2. `module.kms.aws_kms_key.this`: If it is off, turn it on, and set it in the code too.

   ```sh
   aws kms enable-key-rotation --region <REGION> --key-id <KMS_KEY_ID>
   ```

3. `module.kms.aws_kms_key.this`: Rotate now.

   ```sh
   aws kms rotate-key-on-demand --region <REGION> --key-id <KMS_KEY_ID>
   ```

4. `module.kms.aws_kms_key.this`: Check the new rotation is listed.

   ```sh
   aws kms list-key-rotations --region <REGION> --key-id <KMS_KEY_ID>
   ```

5. `module.kms.aws_kms_key.this`: The key ID and ARN do not change and old ciphertext still decrypts: no consumer needs a change.

6. `module.kms.aws_kms_key.this`: Terraform: expect no changes. A diff on key rotation means the code disagrees with the key: set it in the code.

   ```sh
   terraform -chdir=envs/prod plan -target=module.kms.aws_kms_key.this
   ```

7. `module.kms.aws_kms_key.this`: Rollback: a rotation cannot be undone, and nothing breaks if it stays. To stop automatic rotation, turn it off and set it in the code.

   ```sh
   aws kms disable-key-rotation --region <REGION> --key-id <KMS_KEY_ID>
   ```
