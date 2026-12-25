# Renew a certificate

Check why a certificate is not renewing, renew it, and confirm the new expiry.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_app_service_certificate.site`
- `azurerm_app_service_managed_certificate.www`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None for a renewal. A replacement changes what listeners serve, and clients that pin the certificate fail.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete the resource being replaced, and what its change updates; read and write the state; read the root module's resources through its providers
- Azure: `Microsoft.KeyVault/vaults/read`, `Microsoft.Web/certificates/read`, `Microsoft.Web/certificates/write`, `Microsoft.Web/sites/config/read`, `Microsoft.Web/sites/hostNameBindings/read` (for a certificate with a wildcard or several names), `Microsoft.Web/sites/publishxml/action`, `Microsoft.Web/sites/read`, `Microsoft.Web/sites/write`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_VAULT_CERTIFICATE_NAME>` | Name of the certificate in Key Vault. |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<THUMBPRINT>` | Thumbprint of the new certificate, from the certificate list. |
| `<WEBAPP_NAME>` | Name of the App Service app the certificate is bound to. |

## Steps

1. `azurerm_app_service_certificate.site`: *Read.* List the certificates with thumbprint, expiry and host names.

   ```sh
   az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
   ```

   Expected: The certificates are listed with their thumbprints and expiry dates.

2. `azurerm_app_service_certificate.site`: Renew the certificate at its source first: a new version in Key Vault, or a new PFX in the code. A Key Vault certificate syncs to App Service within about a day; import it to force the change now.

3. `azurerm_app_service_certificate.site`: *Change.* Import the new version from Key Vault.

   ```sh
   az webapp config ssl import --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --key-vault <KEY_VAULT_NAME> --key-vault-certificate-name <KEY_VAULT_CERTIFICATE_NAME>
   ```

   Expected: The imported certificate is returned with its thumbprint.

4. `azurerm_app_service_certificate.site`: *Change.* Bind the new thumbprint to the host name.

   ```sh
   az webapp config ssl bind --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --certificate-thumbprint <THUMBPRINT> --ssl-type SNI
   ```

   Expected: The app is returned with the host name's SSL state set to SniEnabled.

5. `azurerm_app_service_certificate.site`: *Read.* Check the new certificate and its expiry.

   ```sh
   az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
   ```

   Expected: The certificates are listed with their thumbprints and expiry dates.

6. `azurerm_app_service_certificate.site`: *Read.* Terraform: the certificate and its binding change together. Expect a diff on the thumbprint until the code carries the new certificate.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_app_service_certificate.site
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

7. `azurerm_app_service_managed_certificate.www`: *Read.* List the certificates with thumbprint, expiry and host names.

   ```sh
   az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
   ```

   Expected: The certificates are listed with their thumbprints and expiry dates.

8. `azurerm_app_service_managed_certificate.www`: App Service renews managed certificates itself. Renewal fails when the custom domain no longer validates: the CNAME or TXT record is gone, or the app is not reachable from the internet. Fix that first.

9. `azurerm_app_service_managed_certificate.www`: *Read.* Terraform: expect no changes. If the domain binding changed, this plan shows it.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_app_service_managed_certificate.www
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

10. `azurerm_app_service_managed_certificate.www`: *Read.* If it will not renew, plan a replacement once the domain validates.

    ```sh
    terraform -chdir=envs/prod plan -replace=azurerm_app_service_managed_certificate.www
    ```

    Expected: The plan marks the resource as to be replaced. Read every other change before going on.

11. `azurerm_app_service_managed_certificate.www`: *Destroy.* Apply the replacement.

    ```sh
    terraform -chdir=envs/prod apply -replace=azurerm_app_service_managed_certificate.www
    ```

    Expected: The apply ends with "Apply complete", and the changes are the ones you read in the plan.

12. `azurerm_app_service_managed_certificate.www`: *Read.* Check the new certificate and its expiry.

    ```sh
    az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
    ```

    Expected: The certificates are listed with their thumbprints and expiry dates.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_app_service_certificate.site`: Bind the old thumbprint again. It stays in the list until you delete it.

2. `azurerm_app_service_managed_certificate.www`: A managed certificate cannot be restored once replaced. Until the replacement is bound, the old one keeps serving.
