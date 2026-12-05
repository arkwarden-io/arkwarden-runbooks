# Rotate an encryption key

Create a new key version. Existing data stays readable with the old version.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `google_kms_crypto_key.data`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_NAME>` | Name of the key. |
| `<KEY_RING>` | Name of the Cloud KMS key ring. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |

## Steps

1. `google_kms_crypto_key.data`: Read the primary version and the rotation schedule. `<REGION>` is the location of the key ring, such as europe-west2 or global.

   ```sh
   gcloud kms keys describe <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID> --format="yaml(primary,rotationPeriod,nextRotationTime)"
   ```

2. `google_kms_crypto_key.data`: Record the current versions.

   ```sh
   gcloud kms keys versions list --key <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID>
   ```

3. `google_kms_crypto_key.data`: Create a new version and make it primary. --primary works for symmetric encryption keys only. An asymmetric key has no primary version: run the command without --primary, then give consumers the new version number.

   ```sh
   gcloud kms keys versions create --key <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID> --primary
   ```

4. `google_kms_crypto_key.data`: Check the new version is enabled and primary.

   ```sh
   gcloud kms keys versions list --key <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID>
   ```

5. `google_kms_crypto_key.data`: Terraform: expect no changes. A diff on the rotation period means the code disagrees with the key: set it in the code.

   ```sh
   terraform -chdir=envs/gcp-prod plan -target=google_kms_crypto_key.data
   ```

6. `google_kms_crypto_key.data`: Rollback: make the previous version primary again. Old versions keep decrypting; do not destroy any.

   ```sh
   gcloud kms keys update <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID> --primary-version <PREVIOUS_VERSION_ID>
   ```
