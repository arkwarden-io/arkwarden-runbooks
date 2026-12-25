# Rotate a secret

Write a new secret version, move consumers to it, and keep the old version until they have.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_secret_manager_secret.payment_api_key`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: A consumer that still holds the old value can fail to authenticate until it is restarted or refreshed.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Google Cloud: `secretmanager.versions.access`, `secretmanager.versions.add`, `secretmanager.versions.disable`, `secretmanager.versions.list`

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

1. `google_secret_manager_secret.payment_api_key`: *Read.* Record the current version number.

   ```sh
   gcloud secrets versions list <SECRET_ID> --project <PROJECT_ID>
   ```

   Expected: The versions are listed with their state; the new one is enabled.

2. `google_secret_manager_secret.payment_api_key`: *Change.* Add the new value from a file as a new version.

   ```sh
   gcloud secrets versions add <SECRET_ID> --data-file <NEW_SECRET_FILE> --project <PROJECT_ID>
   ```

   Expected: A new version number is reported.

3. `google_secret_manager_secret.payment_api_key`: *Read.* Check the new version is enabled.

   ```sh
   gcloud secrets versions list <SECRET_ID> --project <PROJECT_ID>
   ```

   Expected: The versions are listed with their state; the new one is enabled.

4. `google_secret_manager_secret.payment_api_key`: Consumers that read the latest alias get the new version on their next read. Those pinned to a version number need the new number. Restart those that cache it, then check they authenticate.

5. `google_secret_manager_secret.payment_api_key`: *Read.* Terraform: expect no changes. If the code manages a version of this secret, it will conflict with yours: make it ignore the data.

   ```sh
   terraform -chdir=envs/gcp-prod plan -target=google_secret_manager_secret.payment_api_key
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_secret_manager_secret.payment_api_key`: *Read.* Read the previous version's value into a file.

   ```sh
   gcloud secrets versions access <PREVIOUS_VERSION_ID> --secret <SECRET_ID> --out-file <PREVIOUS_SECRET_FILE> --project <PROJECT_ID>
   ```

   Expected: The value is written to the file and not printed.

2. `google_secret_manager_secret.payment_api_key`: *Change.* Add it back as the newest version, then delete the file. This gives readers the old value, but does not set it back where it is used: if a password or key was already changed at the other end, set the old one there too, or add a new value instead.

   ```sh
   gcloud secrets versions add <SECRET_ID> --data-file <PREVIOUS_SECRET_FILE> --project <PROJECT_ID>
   ```

   Expected: A new version number is reported.

3. `google_secret_manager_secret.payment_api_key`: *Change.* Once consumers are healthy, disable the bad version.

   ```sh
   gcloud secrets versions disable <BAD_VERSION_ID> --secret <SECRET_ID> --project <PROJECT_ID>
   ```

   Expected: The version's state is disabled.
