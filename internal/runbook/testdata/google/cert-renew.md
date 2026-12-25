# Renew a certificate

Check why a certificate is not renewing, renew it, and confirm the new expiry.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `google_certificate_manager_certificate.site`
- `google_compute_managed_ssl_certificate.legacy`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None for a renewal. A replacement changes what listeners serve, and clients that pin the certificate fail.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete the resource being replaced, and what its change updates; read and write the state; read the root module's resources through its providers
- Google Cloud: `certificatemanager.certs.get`, `certificatemanager.dnsauthorizations.get`, `compute.sslCertificates.get`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CERTIFICATE_NAME>` | Name of the certificate. |
| `<DNS_AUTHORIZATION_NAME>` | Name of the DNS authorization the certificate uses. |

## Steps

1. `google_certificate_manager_certificate.site`: *Read.* Read the certificate's state, expiry and provisioning issues.

   ```sh
   gcloud certificate-manager certificates describe <CERTIFICATE_NAME> --location global --project acme-prod-1234
   ```

   Expected: The state is ACTIVE, with no provisioning issue.

2. `google_certificate_manager_certificate.site`: *Read.* If it is not ACTIVE, check the DNS authorization it uses. The CNAME it needs must exist and resolve.

   ```sh
   gcloud certificate-manager dns-authorizations describe <DNS_AUTHORIZATION_NAME> --location global --project acme-prod-1234
   ```

   Expected: The CNAME record the authorization needs is shown.

3. `google_certificate_manager_certificate.site`: *Read.* Terraform: expect no changes. A diff on the DNS authorization record is the usual cause.

   ```sh
   terraform -chdir=envs/prod plan -target=google_certificate_manager_certificate.site
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

4. `google_certificate_manager_certificate.site`: *Read.* If it will not renew, plan a replacement. The code needs create_before_destroy and the certificate map entry must reference the new certificate.

   ```sh
   terraform -chdir=envs/prod plan -replace=google_certificate_manager_certificate.site
   ```

   Expected: The plan marks the resource as to be replaced. Read every other change before going on.

5. `google_certificate_manager_certificate.site`: *Destroy.* Apply the replacement.

   ```sh
   terraform -chdir=envs/prod apply -replace=google_certificate_manager_certificate.site
   ```

   Expected: The apply ends with "Apply complete", and the changes are the ones you read in the plan.

6. `google_certificate_manager_certificate.site`: *Read.* Check the new certificate is ACTIVE.

   ```sh
   gcloud certificate-manager certificates describe <CERTIFICATE_NAME> --location global --project acme-prod-1234
   ```

   Expected: The state is ACTIVE, with no provisioning issue.

7. `google_compute_managed_ssl_certificate.legacy`: *Read.* Read the certificate's status, domain status and expiry.

   ```sh
   gcloud compute ssl-certificates describe <CERTIFICATE_NAME> --global --project acme-prod-1234 --format="yaml(managed,expireTime)"
   ```

   Expected: The status is ACTIVE and the expiry is in the future.

8. `google_compute_managed_ssl_certificate.legacy`: A Google-managed certificate renews while its domain points at the load balancer's IP address. PROVISIONING_FAILED_PERMANENTLY or FAILED_NOT_VISIBLE means the DNS record is wrong.

9. `google_compute_managed_ssl_certificate.legacy`: *Read.* Terraform: expect no changes.

   ```sh
   terraform -chdir=envs/prod plan -target=google_compute_managed_ssl_certificate.legacy
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

10. `google_compute_managed_ssl_certificate.legacy`: *Read.* If it will not renew, plan a replacement. The code needs create_before_destroy, and the target proxy must reference the new certificate.

    ```sh
    terraform -chdir=envs/prod plan -replace=google_compute_managed_ssl_certificate.legacy
    ```

    Expected: The plan marks the resource as to be replaced. Read every other change before going on.

11. `google_compute_managed_ssl_certificate.legacy`: *Destroy.* Apply the replacement.

    ```sh
    terraform -chdir=envs/prod apply -replace=google_compute_managed_ssl_certificate.legacy
    ```

    Expected: The apply ends with "Apply complete", and the changes are the ones you read in the plan.

12. `google_compute_managed_ssl_certificate.legacy`: *Read.* Check the new certificate reaches ACTIVE; this can take up to an hour.

    ```sh
    gcloud compute ssl-certificates describe <CERTIFICATE_NAME> --global --project acme-prod-1234 --format="yaml(managed,expireTime)"
    ```

    Expected: The status is ACTIVE and the expiry is in the future.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_certificate_manager_certificate.site`: The old certificate keeps serving until the map entry moves. Point the entry back at it if the new one misbehaves.

2. `google_compute_managed_ssl_certificate.legacy`: Point the target proxy back at the old certificate while it still exists.
