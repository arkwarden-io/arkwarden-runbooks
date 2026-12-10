# Resource catalogue: `production`

28 resources in code, in 7 service areas. The file column links to the line that declares each resource.

- [Containers](#containers): 3
- [Databases](#databases): 4
- [Storage](#storage): 9
- [Networking](#networking): 2
- [Security and identity](#security-and-identity): 8
- [Monitoring](#monitoring): 1
- [Other](#other): 1

## Containers

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_ecs_cluster.main` | `aws_ecs_cluster` | [`envs/prod/main.tf:83`](../../../envs/prod/main.tf#L83) | - | 123456789012 | eu-west-2 | - |
| `aws_ecs_service.api` | `aws_ecs_service` | [`envs/prod/main.tf:141`](../../../envs/prod/main.tf#L141) | - | 123456789012 | eu-west-2 | `owner=payments` |
| `aws_ecs_task_definition.api` | `aws_ecs_task_definition` | [`envs/prod/main.tf:115`](../../../envs/prod/main.tf#L115) | - | 123456789012 | eu-west-2 | - |

## Databases

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_db_instance.replica` | `aws_db_instance` | [`envs/prod/main.tf:173`](../../../envs/prod/main.tf#L173) | - | 123456789012 | eu-west-1 | `owner=payments` |
| `module.database.aws_db_instance.this` | `aws_db_instance` | [`modules/database/main.tf:51`](../../../modules/database/main.tf#L51) | `module.database` | 123456789012 | eu-west-2 | `owner=payments` |
| `module.database.aws_db_parameter_group.this` | `aws_db_parameter_group` | [`modules/database/main.tf:7`](../../../modules/database/main.tf#L7) | `module.database` | 123456789012 | eu-west-2 | - |
| `module.database.aws_db_subnet_group.this` | `aws_db_subnet_group` | [`modules/database/main.tf:1`](../../../modules/database/main.tf#L1) | `module.database` | 123456789012 | eu-west-2 | - |

## Storage

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_s3_bucket.assets` | `aws_s3_bucket` | [`envs/prod/main.tf:30`](../../../envs/prod/main.tf#L30) | - | 123456789012 | eu-west-2 | `owner=payments` |
| `aws_s3_bucket.assets_dr` | `aws_s3_bucket` | [`envs/prod/main.tf:185`](../../../envs/prod/main.tf#L185) | - | 123456789012 | eu-west-1 | `owner=payments` |
| `aws_s3_bucket_public_access_block.assets` | `aws_s3_bucket_public_access_block` | [`envs/prod/main.tf:46`](../../../envs/prod/main.tf#L46) | - | 123456789012 | eu-west-2 | - |
| `aws_s3_bucket_public_access_block.assets_dr` | `aws_s3_bucket_public_access_block` | [`envs/prod/main.tf:201`](../../../envs/prod/main.tf#L201) | - | 123456789012 | eu-west-1 | - |
| `aws_s3_bucket_replication_configuration.assets` | `aws_s3_bucket_replication_configuration` | [`envs/prod/main.tf:294`](../../../envs/prod/main.tf#L294) | - | 123456789012 | eu-west-2 | - |
| `aws_s3_bucket_server_side_encryption_configuration.assets` | `aws_s3_bucket_server_side_encryption_configuration` | [`envs/prod/main.tf:55`](../../../envs/prod/main.tf#L55) | - | 123456789012 | eu-west-2 | - |
| `aws_s3_bucket_server_side_encryption_configuration.assets_dr` | `aws_s3_bucket_server_side_encryption_configuration` | [`envs/prod/main.tf:212`](../../../envs/prod/main.tf#L212) | - | 123456789012 | eu-west-1 | - |
| `aws_s3_bucket_versioning.assets` | `aws_s3_bucket_versioning` | [`envs/prod/main.tf:38`](../../../envs/prod/main.tf#L38) | - | 123456789012 | eu-west-2 | - |
| `aws_s3_bucket_versioning.assets_dr` | `aws_s3_bucket_versioning` | [`envs/prod/main.tf:191`](../../../envs/prod/main.tf#L191) | - | 123456789012 | eu-west-1 | - |

## Networking

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.database.aws_security_group.this` | `aws_security_group` | [`modules/database/main.tf:28`](../../../modules/database/main.tf#L28) | `module.database` | 123456789012 | eu-west-2 | - |
| `module.database.aws_vpc_security_group_ingress_rule.postgres` | `aws_vpc_security_group_ingress_rule` | [`modules/database/main.tf:40`](../../../modules/database/main.tf#L40) | `module.database` | 123456789012 | eu-west-2 | - |

## Security and identity

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_acm_certificate.api` | `aws_acm_certificate` | [`envs/prod/main.tf:74`](../../../envs/prod/main.tf#L74) | - | 123456789012 | eu-west-2 | - |
| `aws_iam_role.execution` | `aws_iam_role` | [`envs/prod/main.tf:97`](../../../envs/prod/main.tf#L97) | - | 123456789012 | - | - |
| `aws_iam_role.replication` | `aws_iam_role` | [`envs/prod/main.tf:227`](../../../envs/prod/main.tf#L227) | - | 123456789012 | - | - |
| `aws_iam_role_policy.replication` | `aws_iam_role_policy` | [`envs/prod/main.tf:288`](../../../envs/prod/main.tf#L288) | - | 123456789012 | - | - |
| `aws_iam_role_policy_attachment.execution` | `aws_iam_role_policy_attachment` | [`envs/prod/main.tf:110`](../../../envs/prod/main.tf#L110) | - | 123456789012 | - | - |
| `aws_kms_alias.main` | `aws_kms_alias` | [`envs/prod/main.tf:11`](../../../envs/prod/main.tf#L11) | - | 123456789012 | eu-west-2 | - |
| `aws_kms_key.main` | `aws_kms_key` | [`envs/prod/main.tf:5`](../../../envs/prod/main.tf#L5) | - | 123456789012 | eu-west-2 | `owner=payments` |
| `aws_secretsmanager_secret.api_key` | `aws_secretsmanager_secret` | [`envs/prod/main.tf:68`](../../../envs/prod/main.tf#L68) | - | 123456789012 | eu-west-2 | `owner=payments` |

## Monitoring

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_cloudwatch_log_group.api` | `aws_cloudwatch_log_group` | [`envs/prod/main.tf:92`](../../../envs/prod/main.tf#L92) | - | 123456789012 | eu-west-2 | - |

## Other

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_appautoscaling_target.api` | `aws_appautoscaling_target` | [`envs/prod/main.tf:163`](../../../envs/prod/main.tf#L163) | - | 123456789012 | eu-west-2 | - |

## Not brought into code

4 resources found by ArkWarden Import and left out of code:

| Type | ID | Account | Reason |
| --- | --- | --- | --- |
| `aws_instance` | `i-07a2e9d15c3b84f60` | 123456789012 | not managed by Terraform |
| `aws_lambda_function` | `ledger-prod-report-export` | 123456789012 | managed by another tool |
| `aws_s3_bucket` | `acme-ledger-prod-legacy-uploads` | 123456789012 | not managed by Terraform |
| `aws_sns_topic` | `arn:aws:sns:eu-west-2:123456789012:ledger-prod-alerts` | 123456789012 | not managed by Terraform |
