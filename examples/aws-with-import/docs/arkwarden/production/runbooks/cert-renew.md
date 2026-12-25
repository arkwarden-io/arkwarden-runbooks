# Renew a certificate

Check why a certificate is not renewing, renew it, and confirm the new expiry.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_acm_certificate.api`

## Before you start

- Owner: payments-platform
- Escalation: On-call engineer (https://example.com/oncall), then Head of platform (platform-lead@example.com)
- Last tested: Not recorded
- Service impact: None for a renewal. A replacement changes what listeners serve, and clients that pin the certificate fail.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete the resource being replaced, and what its change updates; read and write the state; read the root module's resources through its providers
- AWS: `acm:DescribeCertificate`, `acm:RenewCertificate`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CERTIFICATE_ARN>` | ARN of the ACM certificate. |

## Steps

1. `aws_acm_certificate.api`: *Read.* Read status, renewal eligibility, expiry and each domain's validation status.

   ```sh
   aws acm describe-certificate --region eu-west-2 --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"
   ```

   Expected: The status is ISSUED and the expiry date is in the future.

2. `aws_acm_certificate.api`: A public certificate renews itself while its DNS validation record exists. A validation status other than SUCCESS means the record is missing: recreate it in Terraform before anything else.

3. `aws_acm_certificate.api`: *Change.* Renew by hand only a certificate that has been exported; the API renews nothing else.

   ```sh
   aws acm renew-certificate --region eu-west-2 --certificate-arn <CERTIFICATE_ARN>
   ```

   Expected: The command returns with no output.

4. `aws_acm_certificate.api`: *Read.* Check the new expiry and renewal status.

   ```sh
   aws acm describe-certificate --region eu-west-2 --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"
   ```

   Expected: The status is ISSUED and the expiry date is in the future.

5. `aws_acm_certificate.api`: *Read.* Terraform: expect no changes. A diff on validation records is the usual cause of a stuck renewal.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_acm_certificate.api
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

6. `aws_acm_certificate.api`: *Read.* If it cannot renew, plan a replacement. The new certificate has a new ARN; listeners and distributions must switch to it, so the code needs create_before_destroy, and they should take the ARN from an `aws_acm_certificate_validation`, so they move only once it is issued.

   ```sh
   terraform -chdir=envs/prod plan -replace=aws_acm_certificate.api
   ```

   Expected: The plan marks the resource as to be replaced. Read every other change before going on.

7. `aws_acm_certificate.api`: *Destroy.* Apply the replacement. It replaces the certificate, so read the plan first.

   ```sh
   terraform -chdir=envs/prod apply -replace=aws_acm_certificate.api
   ```

   Expected: The apply ends with "Apply complete", and the changes are the ones you read in the plan.

8. `aws_acm_certificate.api`: *Read.* Check the new certificate is ISSUED, then that the listeners serve it. `<CERTIFICATE_ARN>` here is the new one.

   ```sh
   aws acm describe-certificate --region eu-west-2 --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"
   ```

   Expected: The status is ISSUED and the expiry date is in the future.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_acm_certificate.api`: A renewal keeps the ARN and cannot be undone. A replacement deletes the old certificate in the same apply, so there is none to go back to: replace only a certificate that cannot renew.
