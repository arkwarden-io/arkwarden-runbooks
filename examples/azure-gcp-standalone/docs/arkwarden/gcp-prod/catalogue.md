# Resource catalogue: `gcp-prod`

10 resources in code, in 5 service areas. The file column links to the line that declares each resource.

- [Compute](#compute): 1
- [Databases](#databases): 2
- [Storage](#storage): 1
- [Security and identity](#security-and-identity): 5
- [Management and governance](#management-and-governance): 1

## Compute

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.api.google_cloud_run_v2_service.this` | `google_cloud_run_v2_service` | [`modules/gcp-run/main.tf:1`](../../../modules/gcp-run/main.tf#L1) | `module.api` | - | - | - |

## Databases

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.sql.google_sql_database.orders` | `google_sql_database` | [`modules/gcp-sql/main.tf:45`](../../../modules/gcp-sql/main.tf#L45) | `module.sql` | - | - | - |
| `module.sql.google_sql_database_instance.this` | `google_sql_database_instance` | [`modules/gcp-sql/main.tf:1`](../../../modules/gcp-sql/main.tf#L1) | `module.sql` | - | - | - |

## Storage

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.exports.google_storage_bucket.this` | `google_storage_bucket` | [`modules/gcp-bucket/main.tf:1`](../../../modules/gcp-bucket/main.tf#L1) | `module.exports` | - | - | - |

## Security and identity

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `google_kms_crypto_key.data` | `google_kms_crypto_key` | [`envs/gcp-prod/main.tf:30`](../../../envs/gcp-prod/main.tf#L30) | - | - | - | - |
| `google_kms_key_ring.orders` | `google_kms_key_ring` | [`envs/gcp-prod/main.tf:23`](../../../envs/gcp-prod/main.tf#L23) | - | - | - | - |
| `google_secret_manager_secret.payment_api_key` | `google_secret_manager_secret` | [`envs/gcp-prod/main.tf:48`](../../../envs/gcp-prod/main.tf#L48) | - | - | - | - |
| `google_secret_manager_secret_iam_member.api_reads_key` | `google_secret_manager_secret_iam_member` | [`envs/gcp-prod/main.tf:67`](../../../envs/gcp-prod/main.tf#L67) | - | - | - | - |
| `google_service_account.api` | `google_service_account` | [`envs/gcp-prod/main.tf:41`](../../../envs/gcp-prod/main.tf#L41) | - | - | - | - |

## Management and governance

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `google_project_service.apis` | `google_project_service` | [`envs/gcp-prod/main.tf:10`](../../../envs/gcp-prod/main.tf#L10) | - | - | - | - |

## Not brought into code

Nothing is recorded as left out of code.
