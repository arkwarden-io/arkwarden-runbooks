# Architecture overview: `staging`

`staging` is an AWS environment: 20 resources and 1 module call, declared in 1 root module (`envs/staging`). It spans account `210987654321`. Resources are placed in region `eu-west-1`, and 2 have no region. By service area it is spread over 7 areas, led by Security and identity (6) and Storage (4).

## What it contains

- **Containers** (3): `aws_ecs_cluster` (1), `aws_ecs_service` (1) and `aws_ecs_task_definition` (1)
- **Databases** (3): `aws_db_instance` (1), `aws_db_parameter_group` (1) and `aws_db_subnet_group` (1)
- **Storage** (4): `aws_s3_bucket` (1), `aws_s3_bucket_public_access_block` (1), `aws_s3_bucket_server_side_encryption_configuration` (1) and `aws_s3_bucket_versioning` (1)
- **Networking** (2): `aws_security_group` (1) and `aws_vpc_security_group_ingress_rule` (1)
- **Security and identity** (6): `aws_acm_certificate` (1), `aws_iam_role` (1), `aws_iam_role_policy_attachment` (1), `aws_kms_alias` (1), `aws_kms_key` (1) and 1 more
- **Monitoring** (1): `aws_cloudwatch_log_group` (1)
- **Other** (1): `aws_appautoscaling_target` (1)

## Roots

- `envs/staging`: 20 resources, 1 module call

## Accounts and regions

- Accounts: `210987654321` (20)
- Regions: `eu-west-1` (18)
- Without a region: 2

## Module calls

| Module | Source | Version | Resources | Declared in |
| --- | --- | --- | --- | --- |
| `module.database` | `../../modules/database` | local | 5 | [`envs/staging/main.tf:16`](../../../envs/staging/main.tf#L16) |

## How the pieces connect

Square boxes are module calls. Rounded boxes are the resources a root declares directly, grouped by service area. An arrow means the first references the second.

```mermaid
flowchart LR
  n1["module.database<br/>5 resources"]
  n2(["Containers<br/>3 resources"])
  n3(["Monitoring<br/>1 resource"])
  n4(["Other<br/>1 resource"])
  n5(["Security and identity<br/>6 resources"])
  n6(["Storage<br/>4 resources"])
  n1 --> n5
  n2 --> n3
  n2 --> n5
  n4 --> n2
  n6 --> n5
```

## Main dependencies

- The Security and identity resources are referenced by `module.database`, the Containers resources and the Storage resources.
- The Containers resources are referenced by the Other resources.
- The Monitoring resources are referenced by the Containers resources.

## Not in code

Arkwarden Import found 2 resources it did not bring into code: `aws_instance` (1) and `aws_sqs_queue` (1). The [catalogue](catalogue.md#not-brought-into-code) lists each one with its reason.
