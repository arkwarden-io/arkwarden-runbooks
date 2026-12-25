# Rotate an encryption key

Create a new key version. Existing data stays readable with the old version.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_key_vault_key.data`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None expected: old versions keep decrypting. A consumer that names a key version needs the new one.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- Azure: `Microsoft.KeyVault/vaults/keyrotationpolicies/read`, `Microsoft.KeyVault/vaults/keys/rotate/action`, `Microsoft.KeyVault/vaults/keys/versions/read`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_NAME>` | Name of the key. |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |

## Steps

1. `azurerm_key_vault_key.data`: *Read.* Read the rotation policy. On-demand rotation follows it.

   ```sh
   az keyvault key rotation-policy show --vault-name <KEY_VAULT_NAME> --name <KEY_NAME>
   ```

   Expected: The rotation policy is shown.

2. `azurerm_key_vault_key.data`: *Read.* Record the current versions. The version is the last part of each kid.

   ```sh
   az keyvault key list-versions --vault-name <KEY_VAULT_NAME> --name <KEY_NAME> --query "[].{kid:kid,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

   Expected: The versions are listed; after a rotation there is one more, enabled.

3. `azurerm_key_vault_key.data`: *Change.* Rotate now. This creates a new version and makes it the latest.

   ```sh
   az keyvault key rotate --vault-name <KEY_VAULT_NAME> --name <KEY_NAME>
   ```

   Expected: The new key version is returned.

4. `azurerm_key_vault_key.data`: *Read.* Check the new version exists and is enabled.

   ```sh
   az keyvault key list-versions --vault-name <KEY_VAULT_NAME> --name <KEY_NAME> --query "[].{kid:kid,enabled:attributes.enabled,created:attributes.created}" --output table
   ```

   Expected: The versions are listed; after a rotation there is one more, enabled.

5. `azurerm_key_vault_key.data`: Services that use the key by its versionless ID, such as storage encryption with a customer-managed key, or disk encryption with automatic key rotation on, pick up the new version themselves; others need the new version ID.

6. `azurerm_key_vault_key.data`: *Read.* Terraform: expect no changes. A diff on the rotation policy means the code disagrees with the key: set it in the code.

   ```sh
   terraform -chdir=envs/azure-prod plan -target=azurerm_key_vault_key.data
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_key_vault_key.data`: Old versions stay enabled and still decrypt. Point any consumer that broke at the previous version ID. Do not disable or delete versions that hold data.
