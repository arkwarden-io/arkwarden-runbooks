# Rotate an encryption key

Create a new key version. Existing data stays readable with the old version.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `azurerm_key_vault_key.disk`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_NAME>` | Name of the key. |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |

## Steps

1. `azurerm_key_vault_key.disk`: Read the rotation policy. On-demand rotation follows it.

   ```sh
   az keyvault key rotation-policy show --vault-name <KEY_VAULT_NAME> --name <KEY_NAME>
   ```

2. `azurerm_key_vault_key.disk`: Record the current versions. The version is the last part of each kid.

   ```sh
   az keyvault key list-versions --vault-name <KEY_VAULT_NAME> --name <KEY_NAME> --query "[].{kid:kid,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

3. `azurerm_key_vault_key.disk`: Rotate now. This creates a new version and makes it the latest.

   ```sh
   az keyvault key rotate --vault-name <KEY_VAULT_NAME> --name <KEY_NAME>
   ```

4. `azurerm_key_vault_key.disk`: Check the new version exists and is enabled.

   ```sh
   az keyvault key list-versions --vault-name <KEY_VAULT_NAME> --name <KEY_NAME> --query "[].{kid:kid,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

5. `azurerm_key_vault_key.disk`: Services that use the key by its versionless ID, such as storage and disk encryption with customer-managed keys, pick up the new version themselves; others need the new version ID.

6. `azurerm_key_vault_key.disk`: Terraform: expect no changes. A diff on the rotation policy means the code disagrees with the key: set it in the code.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_key_vault_key.disk
   ```

7. `azurerm_key_vault_key.disk`: Rollback: old versions stay enabled and still decrypt. Point any consumer that broke at the previous version ID. Do not disable or delete versions that hold data.
