# Access: `production`

The identities, secret stores, keys and certificates the code of `production` declares, each with what refers to it in the code. What was made by hand is not here.

## Roles and service identities

Who the software and the pipelines act as. Nothing rotates a role: review what it may do and whether it is still used.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `aws_iam_role.execution` | `aws_iam_role` | [`envs/prod/main.tf:102`](../../../envs/prod/main.tf#L102) | `aws_ecs_task_definition.api` and `aws_iam_role_policy_attachment.execution` |
| `aws_iam_role.replication` | `aws_iam_role` | [`envs/prod/main.tf:232`](../../../envs/prod/main.tf#L232) | `aws_iam_role_policy.replication` and `aws_s3_bucket_replication_configuration.assets` |

```sh
aws iam list-roles --query "Roles[].{name:RoleName,created:CreateDate}" --output table
aws iam get-role --role-name <ROLE_NAME> --query Role.RoleLastUsed
```

## Secret stores

The commands list what each store holds, never a value.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `aws_secretsmanager_secret.api_key` | `aws_secretsmanager_secret` | [`envs/prod/main.tf:68`](../../../envs/prod/main.tf#L68) | - | [`secret-rotate`](runbooks/secret-rotate.md) |

```sh
aws secretsmanager list-secrets --region eu-west-2 --query "SecretList[].{name:Name,rotation:RotationEnabled,lastRotated:LastRotatedDate}" --output table
```

## Encryption keys

A key with no procedure is listed with a dash.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `aws_kms_key.main` | `aws_kms_key` | [`envs/prod/main.tf:5`](../../../envs/prod/main.tf#L5) | `aws_iam_role_policy.replication`, `aws_kms_alias.main`, `aws_s3_bucket_server_side_encryption_configuration.assets`, `aws_secretsmanager_secret.api_key` and `module.database.aws_db_instance.this` | [`key-rotate`](runbooks/key-rotate.md) |

## Certificates

The commands show what expires and when.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `aws_acm_certificate.api` | `aws_acm_certificate` | [`envs/prod/main.tf:74`](../../../envs/prod/main.tf#L74) | - | [`cert-renew`](runbooks/cert-renew.md) |

```sh
aws acm list-certificates --region eu-west-2 --query "CertificateSummaryList[].{domain:DomainName,expires:NotAfter,status:Status}" --output table
```

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ROLE_NAME>` | Name of the IAM role. |
