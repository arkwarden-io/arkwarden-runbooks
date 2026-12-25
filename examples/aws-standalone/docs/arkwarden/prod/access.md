# Access: `prod`

The identities, secret stores, keys and certificates the code of `prod` declares, each with what refers to it in the code. What was made by hand is not here.

## Roles and service identities

Who the software and the pipelines act as. Nothing rotates a role: review what it may do and whether it is still used.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.service.aws_iam_role.execution` | `aws_iam_role` | [`modules/service/main.tf:32`](../../../modules/service/main.tf#L32) | `module.service.aws_ecs_task_definition.this`, `module.service.aws_iam_role_policy.read_secrets` and `module.service.aws_iam_role_policy_attachment.execution` |

```sh
aws iam list-roles --query "Roles[].{name:RoleName,created:CreateDate}" --output table
aws iam get-role --role-name <ROLE_NAME> --query Role.RoleLastUsed
```

## Secret stores

The commands list what each store holds, never a value.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `module.api_key.aws_secretsmanager_secret.this` | `aws_secretsmanager_secret` | [`modules/secret/main.tf:3`](../../../modules/secret/main.tf#L3) | `module.service.aws_iam_role_policy.read_secrets` | [`secret-rotate`](runbooks/secret-rotate.md) |

```sh
aws secretsmanager list-secrets --region <REGION> --query "SecretList[].{name:Name,rotation:RotationEnabled,lastRotated:LastRotatedDate}" --output table
```

## Encryption keys

A key with no procedure is listed with a dash.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `module.kms.aws_kms_key.this` | `aws_kms_key` | [`modules/kms/main.tf:1`](../../../modules/kms/main.tf#L1) | `module.api_key.aws_secretsmanager_secret.this`, `module.database.aws_db_instance.this`, `module.kms.aws_kms_alias.this` and `module.storage.aws_s3_bucket_server_side_encryption_configuration.this` | [`key-rotate`](runbooks/key-rotate.md) |

## Certificates

The commands show what expires and when.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `module.certificate.aws_acm_certificate.this` | `aws_acm_certificate` | [`modules/certificate/main.tf:6`](../../../modules/certificate/main.tf#L6) | `module.certificate.aws_acm_certificate_validation.this` and `module.certificate.aws_route53_record.validation` | [`cert-renew`](runbooks/cert-renew.md) |

```sh
aws acm list-certificates --region <REGION> --query "CertificateSummaryList[].{domain:DomainName,expires:NotAfter,status:Status}" --output table
```

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<ROLE_NAME>` | Name of the IAM role. |
