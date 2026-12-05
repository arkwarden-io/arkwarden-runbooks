# Renew a certificate

Check why a certificate is not renewing, renew it, and confirm the new expiry.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `azurerm_app_service_certificate.site`
- `azurerm_app_service_managed_certificate.www`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_VAULT_CERTIFICATE_NAME>` | Name of the certificate in Key Vault. |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<THUMBPRINT>` | Thumbprint of the new certificate, from the certificate list. |
| `<WEBAPP_NAME>` | Name of the App Service app the certificate is bound to. |

## Steps

1. `azurerm_app_service_certificate.site`: List the certificates with thumbprint, expiry and host names.

   ```sh
   az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
   ```

2. `azurerm_app_service_certificate.site`: Renew the certificate at its source first: a new version in Key Vault, or a new PFX in the code. A Key Vault certificate syncs to App Service within about a day; import it to force the change now.

3. `azurerm_app_service_certificate.site`: Import the new version from Key Vault.

   ```sh
   az webapp config ssl import --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --key-vault <KEY_VAULT_NAME> --key-vault-certificate-name <KEY_VAULT_CERTIFICATE_NAME>
   ```

4. `azurerm_app_service_certificate.site`: Bind the new thumbprint to the host name.

   ```sh
   az webapp config ssl bind --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <WEBAPP_NAME> --certificate-thumbprint <THUMBPRINT> --ssl-type SNI
   ```

5. `azurerm_app_service_certificate.site`: Check the new certificate and its expiry.

   ```sh
   az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
   ```

6. `azurerm_app_service_certificate.site`: Terraform: the certificate and its binding change together. Expect a diff on the thumbprint until the code carries the new certificate.

   ```sh
   terraform -chdir=envs/prod plan -target=azurerm_app_service_certificate.site
   ```

7. `azurerm_app_service_certificate.site`: Rollback: bind the old thumbprint again. It stays in the list until you delete it.

8. `azurerm_app_service_managed_certificate.www`: List the certificates with thumbprint, expiry and host names.

   ```sh
   az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
   ```

9. `azurerm_app_service_managed_certificate.www`: App Service renews managed certificates itself. Renewal fails when the custom domain no longer validates: the CNAME or TXT record is gone, or the app is not reachable from the internet. Fix that first.

10. `azurerm_app_service_managed_certificate.www`: Terraform: expect no changes. If the domain binding changed, this plan shows it.

    ```sh
    terraform -chdir=envs/prod plan -target=azurerm_app_service_managed_certificate.www
    ```

11. `azurerm_app_service_managed_certificate.www`: If it will not renew, plan a replacement once the domain validates.

    ```sh
    terraform -chdir=envs/prod plan -replace=azurerm_app_service_managed_certificate.www
    ```

12. `azurerm_app_service_managed_certificate.www`: Apply the replacement.

    ```sh
    terraform -chdir=envs/prod apply -replace=azurerm_app_service_managed_certificate.www
    ```

13. `azurerm_app_service_managed_certificate.www`: Check the new certificate and its expiry.

    ```sh
    az webapp config ssl list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --query "[].{name:name,thumbprint:thumbprint,expires:expirationDate,hosts:hostNames}" --output table
    ```

14. `azurerm_app_service_managed_certificate.www`: Rollback: a managed certificate cannot be restored once replaced. Until the replacement is bound, the old one keeps serving.
