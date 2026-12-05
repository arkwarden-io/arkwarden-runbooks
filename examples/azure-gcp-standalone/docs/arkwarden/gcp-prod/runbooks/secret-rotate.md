# Rotate a secret

Write a new secret version, move consumers to it, and keep the old version until they have.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `google_secret_manager_secret.payment_api_key`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<BAD_VERSION_ID>` | The version to disable, from the version list. |
| `<NEW_SECRET_FILE>` | Path of a file, readable only by you, that holds the new secret value. Delete it afterwards. |
| `<PREVIOUS_SECRET_FILE>` | Path of a file, readable only by you, for the previous secret value. Delete it afterwards. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
| `<SECRET_ID>` | Name of the secret; on AWS its ARN works too. |

## Steps

1. `google_secret_manager_secret.payment_api_key`: Record the current version number.

   ```sh
   gcloud secrets versions list <SECRET_ID> --project <PROJECT_ID>
   ```

2. `google_secret_manager_secret.payment_api_key`: Add the new value from a file as a new version.

   ```sh
   gcloud secrets versions add <SECRET_ID> --data-file <NEW_SECRET_FILE> --project <PROJECT_ID>
   ```

3. `google_secret_manager_secret.payment_api_key`: Check the new version is enabled.

   ```sh
   gcloud secrets versions list <SECRET_ID> --project <PROJECT_ID>
   ```

4. `google_secret_manager_secret.payment_api_key`: Consumers that read the latest alias get the new version on their next read. Those pinned to a version number need the new number. Restart those that cache it, then check they authenticate.

5. `google_secret_manager_secret.payment_api_key`: Terraform: expect no changes. If the code manages a version of this secret, it will conflict with yours: make it ignore the data.

   ```sh
   terraform -chdir=envs/gcp-prod plan -target=google_secret_manager_secret.payment_api_key
   ```

6. `google_secret_manager_secret.payment_api_key`: Rollback: read the previous version's value into a file.

   ```sh
   gcloud secrets versions access <PREVIOUS_VERSION_ID> --secret <SECRET_ID> --out-file <PREVIOUS_SECRET_FILE> --project <PROJECT_ID>
   ```

7. `google_secret_manager_secret.payment_api_key`: Rollback: add it back as the newest version, then delete the file.

   ```sh
   gcloud secrets versions add <SECRET_ID> --data-file <PREVIOUS_SECRET_FILE> --project <PROJECT_ID>
   ```

8. `google_secret_manager_secret.payment_api_key`: Rollback: once consumers are healthy, disable the bad version.

   ```sh
   gcloud secrets versions disable <BAD_VERSION_ID> --secret <SECRET_ID> --project <PROJECT_ID>
   ```
