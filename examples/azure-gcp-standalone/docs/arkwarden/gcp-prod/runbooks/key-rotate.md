# Rotate an encryption key

Create a new key version. Existing data stays readable with the old version.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_kms_crypto_key.data`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None expected: old versions keep decrypting. A consumer that names a key version needs the new one.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Google Cloud: `cloudkms.cryptoKeyVersions.create`, `cloudkms.cryptoKeyVersions.list`, `cloudkms.cryptoKeys.get`, `cloudkms.cryptoKeys.update`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_NAME>` | Name of the key. |
| `<KEY_RING>` | Name of the Cloud KMS key ring. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |

## Steps

1. `google_kms_crypto_key.data`: *Read.* Read the primary version and the rotation schedule. `<REGION>` is the location of the key ring, such as europe-west2 or global.

   ```sh
   gcloud kms keys describe <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID> --format="yaml(primary,rotationPeriod,nextRotationTime)"
   ```

   Expected: The primary version and the rotation period are shown.

2. `google_kms_crypto_key.data`: *Read.* Record the current versions.

   ```sh
   gcloud kms keys versions list --key <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID>
   ```

   Expected: The versions are listed with their state.

3. `google_kms_crypto_key.data`: *Change.* Create a new version and make it primary. --primary works for symmetric encryption keys only. An asymmetric key has no primary version: run the command without --primary, then give consumers the new version number.

   ```sh
   gcloud kms keys versions create --key <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID> --primary
   ```

   Expected: A new version is created without an error.

4. `google_kms_crypto_key.data`: *Read.* Check the new version is enabled and primary.

   ```sh
   gcloud kms keys versions list --key <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID>
   ```

   Expected: The versions are listed with their state.

5. `google_kms_crypto_key.data`: *Read.* Terraform: expect no changes. A diff on the rotation period means the code disagrees with the key: set it in the code.

   ```sh
   terraform -chdir=envs/gcp-prod plan -target=google_kms_crypto_key.data
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_kms_crypto_key.data`: *Change.* Make the previous version primary again. Old versions keep decrypting; do not destroy any.

   ```sh
   gcloud kms keys update <KEY_NAME> --keyring <KEY_RING> --location <REGION> --project <PROJECT_ID> --primary-version <PREVIOUS_VERSION_ID>
   ```

   Expected: The key is returned with the previous version as primary.
