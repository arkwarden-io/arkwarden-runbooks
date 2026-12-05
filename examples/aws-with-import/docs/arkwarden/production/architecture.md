# Architecture overview: `production`

`production` is an AWS environment: 25 resources and 1 module call, declared in 1 root module (`envs/prod`). It spans account `123456789012`. Resources are placed in regions `eu-west-2` and `eu-west-1`, and 3 have no region. By service area it is mostly Storage and Security and identity (7 each), then Databases (4).

## What it contains

- **Containers** (3): `aws_ecs_cluster` (1), `aws_ecs_service` (1) and `aws_ecs_task_definition` (1)
- **Databases** (4): `aws_db_instance` (2), `aws_db_parameter_group` (1) and `aws_db_subnet_group` (1)
- **Storage** (7): `aws_s3_bucket` (2), `aws_s3_bucket_versioning` (2), `aws_s3_bucket_public_access_block` (1), `aws_s3_bucket_replication_configuration` (1) and `aws_s3_bucket_server_side_encryption_configuration` (1)
- **Networking** (2): `aws_security_group` (1) and `aws_vpc_security_group_ingress_rule` (1)
- **Security and identity** (7): `aws_iam_role` (2), `aws_acm_certificate` (1), `aws_iam_role_policy_attachment` (1), `aws_kms_alias` (1), `aws_kms_key` (1) and 1 more
- **Monitoring** (1): `aws_cloudwatch_log_group` (1)
- **Other** (1): `aws_appautoscaling_target` (1)

## Roots

- `envs/prod`: 25 resources, 1 module call

## Accounts and regions

- Accounts: `123456789012` (25)
- Regions: `eu-west-2` (19), `eu-west-1` (3)
- Without a region: 3

## Module calls

| Module | Source | Version | Resources | Declared in |
| --- | --- | --- | --- | --- |
| `module.database` | `../../modules/database` | local | 5 | [`envs/prod/main.tf:16`](../../../envs/prod/main.tf#L16) |

## How the pieces connect

Square boxes are module calls. Rounded boxes are the resources a root declares directly, grouped by service area. An arrow means the first references the second.

```mermaid
flowchart LR
  n1["module.database<br/>5 resources"]
  n2(["Containers<br/>3 resources"])
  n3(["Databases<br/>1 resource"])
  n4(["Monitoring<br/>1 resource"])
  n5(["Other<br/>1 resource"])
  n6(["Security and identity<br/>7 resources"])
  n7(["Storage<br/>7 resources"])
  n1 --> n6
  n2 --> n4
  n2 --> n6
  n3 --> n1
  n5 --> n2
  n7 --> n6
```

## Main dependencies

- The Security and identity resources are referenced by `module.database`, the Containers resources and the Storage resources.
- `module.database` is referenced by the Databases resources.
- The Containers resources are referenced by the Other resources.
- The Monitoring resources are referenced by the Containers resources.

## Not in code

ArkWarden Import found 4 resources it did not bring into code: `aws_instance` (1), `aws_lambda_function` (1), `aws_s3_bucket` (1) and `aws_sns_topic` (1). The [catalogue](catalogue.md#not-brought-into-code) lists each one with its reason.
