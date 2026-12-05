# Architecture overview: `gcp-prod`

`gcp-prod` is a Google Cloud environment: 10 resources and 3 module calls, declared in 1 root module (`envs/gcp-prod`). By service area it is mostly Security and identity (5) and Databases (2).

## What it contains

- **Compute** (1): `google_cloud_run_v2_service` (1)
- **Databases** (2): `google_sql_database` (1) and `google_sql_database_instance` (1)
- **Storage** (1): `google_storage_bucket` (1)
- **Security and identity** (5): `google_kms_crypto_key` (1), `google_kms_key_ring` (1), `google_secret_manager_secret` (1), `google_secret_manager_secret_iam_member` (1) and `google_service_account` (1)
- **Management and governance** (1): `google_project_service` (1)

## Roots

- `envs/gcp-prod`: 10 resources, 3 module calls

## Accounts and regions

Neither the Terraform nor the inventory names an account or region for these resources.

## Module calls

| Module | Source | Version | Resources | Declared in |
| --- | --- | --- | --- | --- |
| `module.api` | `../../modules/gcp-run` | local | 1 | [`envs/gcp-prod/main.tf:95`](../../../envs/gcp-prod/main.tf#L95) |
| `module.exports` | `../../modules/gcp-bucket` | local | 1 | [`envs/gcp-prod/main.tf:86`](../../../envs/gcp-prod/main.tf#L86) |
| `module.sql` | `../../modules/gcp-sql` | local | 2 | [`envs/gcp-prod/main.tf:73`](../../../envs/gcp-prod/main.tf#L73) |

## How the pieces connect

Square boxes are module calls. Rounded boxes are the resources a root declares directly, grouped by service area. An arrow means the first references the second.

```mermaid
flowchart LR
  n1["module.api<br/>1 resource"]
  n2["module.exports<br/>1 resource"]
  n3["module.sql<br/>2 resources"]
  n4(["Management and governance<br/>1 resource"])
  n5(["Security and identity<br/>5 resources"])
  n1 --> n4
  n1 --> n5
  n2 --> n5
  n3 --> n4
  n3 --> n5
  n5 --> n4
```

## Main dependencies

- The Management and governance resources are referenced by `module.api`, `module.sql` and the Security and identity resources.
- The Security and identity resources are referenced by `module.api`, `module.exports` and `module.sql`.

