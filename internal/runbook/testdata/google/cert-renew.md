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

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- Google Cloud: `certificatemanager.certs.get`, `certificatemanager.dnsauthorizations.get`, `compute.sslCertificates.get`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CERTIFICATE_NAME>` | Name of the certificate. |
| `<DNS_AUTHORIZATION_NAME>` | Name of the DNS authorization the certificate uses. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |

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

4. `google_certificate_manager_certificate.site`: If it will not renew, replace it in two changes: with -replace, the map entry moves to a certificate that may not be provisioned yet. First add a second certificate in code, with a new name and a DNS authorization (one with load balancer authorization provisions only once it is in use), and leave the map entry on this one.

5. `google_certificate_manager_certificate.site`: *Read.* Plan and save the plan. It must destroy nothing.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

6. `google_certificate_manager_certificate.site`: *Destroy.* Apply exactly that plan.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

7. `google_certificate_manager_certificate.site`: *Read.* Wait until the new certificate is ACTIVE; this can take an hour. `<CERTIFICATE_NAME>` here is the new one.

   ```sh
   gcloud certificate-manager certificates describe <CERTIFICATE_NAME> --location global --project acme-prod-1234
   ```

   Expected: The state is ACTIVE, with no provisioning issue.

8. `google_certificate_manager_certificate.site`: Then move the certificate map entry to the new certificate and remove the old one from the code, in a second change planned and applied the same way.

9. `google_compute_managed_ssl_certificate.legacy`: *Read.* Read the certificate's status, domain status and expiry.

   ```sh
   gcloud compute ssl-certificates describe <CERTIFICATE_NAME> --global --project acme-prod-1234 --format="yaml(managed,expireTime)"
   ```

   Expected: The status is ACTIVE and the expiry is in the future.

10. `google_compute_managed_ssl_certificate.legacy`: A Google-managed certificate renews while its domain points at the load balancer's IP address. PROVISIONING_FAILED_PERMANENTLY or FAILED_NOT_VISIBLE means the DNS record is wrong.

11. `google_compute_managed_ssl_certificate.legacy`: *Read.* Terraform: expect no changes.

    ```sh
    terraform -chdir=envs/prod plan -target=google_compute_managed_ssl_certificate.legacy
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

12. `google_compute_managed_ssl_certificate.legacy`: If it will not renew, replace it in two changes: with -replace, the target proxy moves to a certificate that is still provisioning, and HTTPS can fail for up to an hour. First add a second certificate in code, with a new name, and list both on the target proxy.

13. `google_compute_managed_ssl_certificate.legacy`: *Read.* Plan and save the plan. It must destroy nothing.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

14. `google_compute_managed_ssl_certificate.legacy`: *Destroy.* Apply exactly that plan.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

15. `google_compute_managed_ssl_certificate.legacy`: *Read.* Wait until the new certificate is ACTIVE; this can take an hour. `<CERTIFICATE_NAME>` here is the new one.

    ```sh
    gcloud compute ssl-certificates describe <CERTIFICATE_NAME> --global --project acme-prod-1234 --format="yaml(managed,expireTime)"
    ```

    Expected: The status is ACTIVE and the expiry is in the future.

16. `google_compute_managed_ssl_certificate.legacy`: Then remove the old certificate from the proxy and the code, in a second change planned and applied the same way.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `google_certificate_manager_certificate.site`: Until the second change, the old certificate is still there: revert the first change to remove the new one.

2. `google_compute_managed_ssl_certificate.legacy`: Until the second change, the old certificate is still there: revert the first change to remove the new one.
