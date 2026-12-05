# Renew a certificate

Check why a certificate is not renewing, renew it, and confirm the new expiry.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.certificate.aws_acm_certificate.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<CERTIFICATE_ARN>` | ARN of the ACM certificate. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |

## Steps

1. `module.certificate.aws_acm_certificate.this`: Read status, renewal eligibility, expiry and each domain's validation status.

   ```sh
   aws acm describe-certificate --region <REGION> --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"
   ```

2. `module.certificate.aws_acm_certificate.this`: A public certificate renews itself while its DNS validation record exists. A validation status other than SUCCESS means the record is missing: recreate it in Terraform before anything else.

3. `module.certificate.aws_acm_certificate.this`: Renew by hand only for an exported private certificate; the API renews nothing else.

   ```sh
   aws acm renew-certificate --region <REGION> --certificate-arn <CERTIFICATE_ARN>
   ```

4. `module.certificate.aws_acm_certificate.this`: Check the new expiry and renewal status.

   ```sh
   aws acm describe-certificate --region <REGION> --certificate-arn <CERTIFICATE_ARN> --query "Certificate.{status:Status,renewalEligibility:RenewalEligibility,notAfter:NotAfter,renewal:RenewalSummary.RenewalStatus,validation:DomainValidationOptions[].ValidationStatus}"
   ```

5. `module.certificate.aws_acm_certificate.this`: Terraform: expect no changes. A diff on validation records is the usual cause of a stuck renewal.

   ```sh
   terraform -chdir=envs/prod plan -target=module.certificate.aws_acm_certificate.this
   ```

6. `module.certificate.aws_acm_certificate.this`: If it cannot renew, plan a replacement. The new certificate has a new ARN; listeners and distributions must switch to it, so the code needs create_before_destroy.

   ```sh
   terraform -chdir=envs/prod plan -replace=module.certificate.aws_acm_certificate.this
   ```

7. `module.certificate.aws_acm_certificate.this`: Apply the replacement and check the listeners serve the new certificate.

   ```sh
   terraform -chdir=envs/prod apply -replace=module.certificate.aws_acm_certificate.this
   ```

8. `module.certificate.aws_acm_certificate.this`: Rollback: renewal keeps the ARN and cannot be undone. After a replacement, point listeners back at the previous ARN; the old certificate is kept until it is destroyed.
