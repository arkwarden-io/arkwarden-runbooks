# Renew a certificate

Check why a certificate is not renewing, renew it, and confirm the new expiry.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `aws_acm_certificate.api`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CERTIFICATE_ARN>` | ARN of the ACM certificate. |

## Steps

1. `aws_acm_certificate.api`: Read status, renewal eligibility, expiry and each domain's validation status.

   ```sh
   aws acm describe-certificate --region eu-west-1 --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"
   ```

2. `aws_acm_certificate.api`: A public certificate renews itself while its DNS validation record exists. A validation status other than SUCCESS means the record is missing: recreate it in Terraform before anything else.

3. `aws_acm_certificate.api`: Renew by hand only for an exported private certificate; the API renews nothing else.

   ```sh
   aws acm renew-certificate --region eu-west-1 --certificate-arn <CERTIFICATE_ARN>
   ```

4. `aws_acm_certificate.api`: Check the new expiry and renewal status.

   ```sh
   aws acm describe-certificate --region eu-west-1 --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"
   ```

5. `aws_acm_certificate.api`: Terraform: expect no changes. A diff on validation records is the usual cause of a stuck renewal.

   ```sh
   terraform -chdir=envs/staging plan -target=aws_acm_certificate.api
   ```

6. `aws_acm_certificate.api`: If it cannot renew, plan a replacement. The new certificate has a new ARN; listeners and distributions must switch to it, so the code needs create_before_destroy.

   ```sh
   terraform -chdir=envs/staging plan -replace=aws_acm_certificate.api
   ```

7. `aws_acm_certificate.api`: Apply the replacement and check the listeners serve the new certificate.

   ```sh
   terraform -chdir=envs/staging apply -replace=aws_acm_certificate.api
   ```

8. `aws_acm_certificate.api`: Rollback: renewal keeps the ARN and cannot be undone. After a replacement, point listeners back at the previous ARN; the old certificate is kept until it is destroyed.
