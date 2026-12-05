# Rotate a secret

Write a new secret version, move consumers to it, and keep the old version until they have.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `azurerm_key_vault_secret.payment_api_key`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |
| `<NEW_SECRET_FILE>` | Path of a file, readable only by you, that holds the new secret value. Delete it afterwards. |
| `<PREVIOUS_SECRET_FILE>` | Path of a file, readable only by you, for the previous secret value. Delete it afterwards. |
| `<PREVIOUS_VERSION_ID>` | The version that was current before the change, noted from the version list. |
| `<SECRET_NAME>` | Name of the Key Vault secret. |

## Steps

1. `azurerm_key_vault_secret.payment_api_key`: Record the current version. It is the last part of the id.

   ```sh
   az keyvault secret list-versions --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --query "[].{id:id,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

2. `azurerm_key_vault_secret.payment_api_key`: Write the new value from a file as a new version. Only its ID is printed, never the value.

   ```sh
   az keyvault secret set --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --file <NEW_SECRET_FILE> --query id --output tsv
   ```

3. `azurerm_key_vault_secret.payment_api_key`: Check the new version is enabled and newest.

   ```sh
   az keyvault secret list-versions --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --query "[].{id:id,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

4. `azurerm_key_vault_secret.payment_api_key`: Consumers that read the secret without a version get the new one on their next read. Restart those that cache it, then check they authenticate.

5. `azurerm_key_vault_secret.payment_api_key`: Terraform: expect no changes. If the code sets the value, it will overwrite your rotation on the next apply: make the code ignore the value, or change it there instead.

   ```sh
   terraform -chdir=envs/azure-prod plan -target=azurerm_key_vault_secret.payment_api_key
   ```

6. `azurerm_key_vault_secret.payment_api_key`: Rollback: fetch the previous version's value into a file.

   ```sh
   az keyvault secret download --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --version <PREVIOUS_VERSION_ID> --file <PREVIOUS_SECRET_FILE>
   ```

7. `azurerm_key_vault_secret.payment_api_key`: Rollback: write it back as the newest version, then delete the file.

   ```sh
   az keyvault secret set --vault-name <KEY_VAULT_NAME> --name <SECRET_NAME> --file <PREVIOUS_SECRET_FILE> --query id --output tsv
   ```
