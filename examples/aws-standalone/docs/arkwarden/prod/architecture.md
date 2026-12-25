# Architecture overview: `prod`

`prod` is an AWS environment: 48 resources and 7 module calls, declared in 1 root module (`envs/prod`). By service area it is mostly Networking (24), Security and identity (8) and Storage (6).

## What it contains

- **Containers** (3): `aws_ecs_cluster` (1), `aws_ecs_service` (1) and `aws_ecs_task_definition` (1)
- **Databases** (3): `aws_db_instance` (1), `aws_db_parameter_group` (1) and `aws_db_subnet_group` (1)
- **Storage** (6): `aws_s3_bucket` (1), `aws_s3_bucket_lifecycle_configuration` (1), `aws_s3_bucket_ownership_controls` (1), `aws_s3_bucket_public_access_block` (1), `aws_s3_bucket_server_side_encryption_configuration` (1) and 1 more
- **Networking** (24): `aws_security_group` (3), `aws_vpc_security_group_ingress_rule` (3), `aws_route` (2), `aws_route_table` (2), `aws_route_table_association` (2) and 10 more
- **Security and identity** (8): `aws_acm_certificate` (1), `aws_acm_certificate_validation` (1), `aws_iam_role` (1), `aws_iam_role_policy` (1), `aws_iam_role_policy_attachment` (1) and 3 more
- **Monitoring** (2): `aws_cloudwatch_log_group` (1) and `aws_cloudwatch_metric_alarm` (1)
- **Other** (2): `aws_appautoscaling_policy` (1) and `aws_appautoscaling_target` (1)

## Roots

- `envs/prod`: 48 resources, 7 module calls

## Accounts and regions

Neither the Terraform nor the inventory names an account or region for these resources.

## Module calls

| Module | Source | Version | Resources | Declared in |
| --- | --- | --- | --- | --- |
| `module.api_key` | `../../modules/secret` | local | 1 | [`envs/prod/main.tf:49`](../../../envs/prod/main.tf#L49) |
| `module.certificate` | `../../modules/certificate` | local | 3 | [`envs/prod/main.tf:58`](../../../envs/prod/main.tf#L58) |
| `module.database` | `../../modules/database` | local | 6 | [`envs/prod/main.tf:35`](../../../envs/prod/main.tf#L35) |
| `module.kms` | `../../modules/kms` | local | 2 | [`envs/prod/main.tf:20`](../../../envs/prod/main.tf#L20) |
| `module.network` | `../../modules/network` | local | 12 | [`envs/prod/main.tf:12`](../../../envs/prod/main.tf#L12) |
| `module.service` | `../../modules/service` | local | 18 | [`envs/prod/main.tf:65`](../../../envs/prod/main.tf#L65) |
| `module.storage` | `../../modules/storage` | local | 6 | [`envs/prod/main.tf:28`](../../../envs/prod/main.tf#L28) |

## How the pieces connect

Square boxes are module calls. Rounded boxes are the resources a root declares directly, grouped by service area. An arrow means the first references the second.

```mermaid
flowchart LR
  n1["module.api_key<br/>1 resource"]
  n2["module.certificate<br/>3 resources"]
  n3["module.database<br/>6 resources"]
  n4["module.kms<br/>2 resources"]
  n5["module.network<br/>12 resources"]
  n6["module.service<br/>18 resources"]
  n7["module.storage<br/>6 resources"]
  n1 --> n4
  n3 --> n4
  n3 --> n5
  n6 --> n1
  n6 --> n2
  n6 --> n3
  n6 --> n5
  n7 --> n4
```

## Main dependencies

- `module.kms` is referenced by `module.api_key`, `module.database` and `module.storage`.
- `module.network` is referenced by `module.database` and `module.service`.
- `module.api_key` is referenced by `module.service`.
- `module.certificate` is referenced by `module.service`.
- `module.database` is referenced by `module.service`.

