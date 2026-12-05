# Renew a certificate

Check why a certificate is not renewing, renew it, and confirm the new expiry.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `google_certificate_manager_certificate.site`
- `google_compute_managed_ssl_certificate.legacy`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CERTIFICATE_NAME>` | Name of the certificate. |
| `<DNS_AUTHORIZATION_NAME>` | Name of the DNS authorization the certificate uses. |

## Steps

1. `google_certificate_manager_certificate.site`: Read the certificate's state, expiry and provisioning issues.

   ```sh
   gcloud certificate-manager certificates describe <CERTIFICATE_NAME> --location global --project acme-prod-1234
   ```

2. `google_certificate_manager_certificate.site`: If it is not ACTIVE, check the DNS authorization it uses. The CNAME it needs must exist and resolve.

   ```sh
   gcloud certificate-manager dns-authorizations describe <DNS_AUTHORIZATION_NAME> --location global --project acme-prod-1234
   ```

3. `google_certificate_manager_certificate.site`: Terraform: expect no changes. A diff on the DNS authorization record is the usual cause.

   ```sh
   terraform -chdir=envs/prod plan -target=google_certificate_manager_certificate.site
   ```

4. `google_certificate_manager_certificate.site`: If it will not renew, plan a replacement. The code needs create_before_destroy and the certificate map entry must reference the new certificate.

   ```sh
   terraform -chdir=envs/prod plan -replace=google_certificate_manager_certificate.site
   ```

5. `google_certificate_manager_certificate.site`: Apply the replacement.

   ```sh
   terraform -chdir=envs/prod apply -replace=google_certificate_manager_certificate.site
   ```

6. `google_certificate_manager_certificate.site`: Check the new certificate is ACTIVE.

   ```sh
   gcloud certificate-manager certificates describe <CERTIFICATE_NAME> --location global --project acme-prod-1234
   ```

7. `google_certificate_manager_certificate.site`: Rollback: the old certificate keeps serving until the map entry moves. Point the entry back at it if the new one misbehaves.

8. `google_compute_managed_ssl_certificate.legacy`: Read the certificate's status, domain status and expiry.

   ```sh
   gcloud compute ssl-certificates describe <CERTIFICATE_NAME> --global --project acme-prod-1234 --format="yaml(managed,expireTime)"
   ```

9. `google_compute_managed_ssl_certificate.legacy`: A Google-managed certificate renews while its domain points at the load balancer's IP address. PROVISIONING_FAILED_PERMANENTLY or FAILED_NOT_VISIBLE means the DNS record is wrong.

10. `google_compute_managed_ssl_certificate.legacy`: Terraform: expect no changes.

    ```sh
    terraform -chdir=envs/prod plan -target=google_compute_managed_ssl_certificate.legacy
    ```

11. `google_compute_managed_ssl_certificate.legacy`: If it will not renew, plan a replacement. The code needs create_before_destroy, and the target proxy must reference the new certificate.

    ```sh
    terraform -chdir=envs/prod plan -replace=google_compute_managed_ssl_certificate.legacy
    ```

12. `google_compute_managed_ssl_certificate.legacy`: Apply the replacement.

    ```sh
    terraform -chdir=envs/prod apply -replace=google_compute_managed_ssl_certificate.legacy
    ```

13. `google_compute_managed_ssl_certificate.legacy`: Check the new certificate reaches ACTIVE; this can take up to an hour.

    ```sh
    gcloud compute ssl-certificates describe <CERTIFICATE_NAME> --global --project acme-prod-1234 --format="yaml(managed,expireTime)"
    ```

14. `google_compute_managed_ssl_certificate.legacy`: Rollback: point the target proxy back at the old certificate while it still exists.
