# Resource catalogue: `staging`

20 resources in code, in 7 service areas. The file column links to the line that declares each resource.

- [Containers](#containers): 3
- [Databases](#databases): 3
- [Storage](#storage): 4
- [Networking](#networking): 2
- [Security and identity](#security-and-identity): 6
- [Monitoring](#monitoring): 1
- [Other](#other): 1

## Containers

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_ecs_cluster.main` | `aws_ecs_cluster` | [`envs/staging/main.tf:83`](../../../envs/staging/main.tf#L83) | - | 210987654321 | eu-west-1 | - |
| `aws_ecs_service.api` | `aws_ecs_service` | [`envs/staging/main.tf:141`](../../../envs/staging/main.tf#L141) | - | 210987654321 | eu-west-1 | `owner=platform` |
| `aws_ecs_task_definition.api` | `aws_ecs_task_definition` | [`envs/staging/main.tf:115`](../../../envs/staging/main.tf#L115) | - | 210987654321 | eu-west-1 | - |

## Databases

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.database.aws_db_instance.this` | `aws_db_instance` | [`modules/database/main.tf:51`](../../../modules/database/main.tf#L51) | `module.database` | 210987654321 | eu-west-1 | `owner=platform` |
| `module.database.aws_db_parameter_group.this` | `aws_db_parameter_group` | [`modules/database/main.tf:7`](../../../modules/database/main.tf#L7) | `module.database` | 210987654321 | eu-west-1 | - |
| `module.database.aws_db_subnet_group.this` | `aws_db_subnet_group` | [`modules/database/main.tf:1`](../../../modules/database/main.tf#L1) | `module.database` | 210987654321 | eu-west-1 | - |

## Storage

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_s3_bucket.assets` | `aws_s3_bucket` | [`envs/staging/main.tf:30`](../../../envs/staging/main.tf#L30) | - | 210987654321 | eu-west-1 | `owner=platform` |
| `aws_s3_bucket_public_access_block.assets` | `aws_s3_bucket_public_access_block` | [`envs/staging/main.tf:46`](../../../envs/staging/main.tf#L46) | - | 210987654321 | eu-west-1 | - |
| `aws_s3_bucket_server_side_encryption_configuration.assets` | `aws_s3_bucket_server_side_encryption_configuration` | [`envs/staging/main.tf:55`](../../../envs/staging/main.tf#L55) | - | 210987654321 | eu-west-1 | - |
| `aws_s3_bucket_versioning.assets` | `aws_s3_bucket_versioning` | [`envs/staging/main.tf:38`](../../../envs/staging/main.tf#L38) | - | 210987654321 | eu-west-1 | - |

## Networking

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.database.aws_security_group.this` | `aws_security_group` | [`modules/database/main.tf:28`](../../../modules/database/main.tf#L28) | `module.database` | 210987654321 | eu-west-1 | - |
| `module.database.aws_vpc_security_group_ingress_rule.postgres` | `aws_vpc_security_group_ingress_rule` | [`modules/database/main.tf:40`](../../../modules/database/main.tf#L40) | `module.database` | 210987654321 | eu-west-1 | - |

## Security and identity

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_acm_certificate.api` | `aws_acm_certificate` | [`envs/staging/main.tf:74`](../../../envs/staging/main.tf#L74) | - | 210987654321 | eu-west-1 | - |
| `aws_iam_role.execution` | `aws_iam_role` | [`envs/staging/main.tf:97`](../../../envs/staging/main.tf#L97) | - | 210987654321 | - | - |
| `aws_iam_role_policy_attachment.execution` | `aws_iam_role_policy_attachment` | [`envs/staging/main.tf:110`](../../../envs/staging/main.tf#L110) | - | 210987654321 | - | - |
| `aws_kms_alias.main` | `aws_kms_alias` | [`envs/staging/main.tf:11`](../../../envs/staging/main.tf#L11) | - | 210987654321 | eu-west-1 | - |
| `aws_kms_key.main` | `aws_kms_key` | [`envs/staging/main.tf:5`](../../../envs/staging/main.tf#L5) | - | 210987654321 | eu-west-1 | `owner=platform` |
| `aws_secretsmanager_secret.api_key` | `aws_secretsmanager_secret` | [`envs/staging/main.tf:68`](../../../envs/staging/main.tf#L68) | - | 210987654321 | eu-west-1 | `owner=platform` |

## Monitoring

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_cloudwatch_log_group.api` | `aws_cloudwatch_log_group` | [`envs/staging/main.tf:92`](../../../envs/staging/main.tf#L92) | - | 210987654321 | eu-west-1 | - |

## Other

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `aws_appautoscaling_target.api` | `aws_appautoscaling_target` | [`envs/staging/main.tf:163`](../../../envs/staging/main.tf#L163) | - | 210987654321 | eu-west-1 | - |

## Not brought into code

2 resources found by ArkWarden Import and left out of code:

| Type | ID | Account | Reason |
| --- | --- | --- | --- |
| `aws_instance` | `i-0c41d7a93be6f2058` | 210987654321 | not managed by Terraform |
| `aws_sqs_queue` | `ledger-staging-events` | 210987654321 | managed by CloudFormation |
