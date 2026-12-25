# Rotate a secret

Write a new secret version, move consumers to it, and keep the old version until they have.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_key_vault_secret.payment_api_key`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: A consumer that still holds the old value can fail to authenticate until it is restarted or refreshed.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Azure: `Microsoft.KeyVault/vaults/secrets/getSecret/action`, `Microsoft.KeyVault/vaults/secrets/readMetadata/action`, `Microsoft.KeyVault/vaults/secrets/setSecret/action`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |
| `<NEW_SECRET_FILE>` | Path of a file, readable only by you, that holds the new secret value. Delete it afterwards. |
| `<PREVIOUS_SECRET_FILE>` | Path of a file, readable only by you, for the previous secret value. Delete it afterwards. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<SECRET_NAME>` | Name of the Key Vault secret. |

## Steps

1. `azurerm_key_vault_secret.payment_api_key`: *Read.* Record the current version. It is the last part of the id.

   ```sh
   az keyvault secret list-versions --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --query "[].{id:id,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

   Expected: The versions are listed with their created times.

2. `azurerm_key_vault_secret.payment_api_key`: *Change.* Write the new value from a file as a new version. Only its ID is printed, never the value.

   ```sh
   az keyvault secret set --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --file <NEW_SECRET_FILE> --query id --output tsv
   ```

   Expected: The new version's ID is printed, and nothing else.

3. `azurerm_key_vault_secret.payment_api_key`: *Read.* Check the new version is enabled and newest.

   ```sh
   az keyvault secret list-versions --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --query "[].{id:id,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

   Expected: The versions are listed with their created times.

4. `azurerm_key_vault_secret.payment_api_key`: Consumers that read the secret without a version get the new one on their next read. Restart those that cache it, then check they authenticate.

5. `azurerm_key_vault_secret.payment_api_key`: *Read.* Terraform: expect no changes. If the code sets the value, it will overwrite your rotation on the next apply: make the code ignore the value, or change it there instead.

   ```sh
   terraform -chdir=envs/azure-prod plan -target=azurerm_key_vault_secret.payment_api_key
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_key_vault_secret.payment_api_key`: *Read.* Fetch the previous version's value into a file.

   ```sh
   az keyvault secret download --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --version <PREVIOUS_VERSION_ID> --file <PREVIOUS_SECRET_FILE>
   ```

   Expected: The value is written to the file and not printed.

2. `azurerm_key_vault_secret.payment_api_key`: *Change.* Write it back as the newest version, then delete the file. This gives readers the old value, but does not set it back where it is used: if a password or key was already changed at the other end, set the old one there too, or add a new value instead.

   ```sh
   az keyvault secret set --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --file <PREVIOUS_SECRET_FILE> --query id --output tsv
   ```

   Expected: The new version's ID is printed, and nothing else.
