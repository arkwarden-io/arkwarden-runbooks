# Access: `azure-prod`

The identities, secret stores, keys and certificates the code of `azure-prod` declares, each with what refers to it in the code. What was made by hand is not here.

## Secret stores

The commands list what each store holds, never a value.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `azurerm_key_vault.this` | `azurerm_key_vault` | [`envs/azure-prod/main.tf:64`](../../../envs/azure-prod/main.tf#L64) | `azurerm_key_vault_key.data`, `azurerm_key_vault_secret.payment_api_key` and `azurerm_role_assignment.secret_officer` | - |
| `azurerm_key_vault_secret.payment_api_key` | `azurerm_key_vault_secret` | [`envs/azure-prod/main.tf:90`](../../../envs/azure-prod/main.tf#L90) | - | [`secret-rotate`](runbooks/secret-rotate.md) |

```sh
az keyvault secret list --vault-name <KEY_VAULT_NAME> --query "[].{name:name,expires:attributes.expires}" --output table
```

## Encryption keys

A key with no procedure is listed with a dash.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `azurerm_key_vault_key.data` | `azurerm_key_vault_key` | [`envs/azure-prod/main.tf:105`](../../../envs/azure-prod/main.tf#L105) | - | [`key-rotate`](runbooks/key-rotate.md) |

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |
