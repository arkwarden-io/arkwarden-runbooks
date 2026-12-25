# Resource catalogue: `gcp-prod`

10 resources in code, in 5 service areas. The name is the one in the cloud where the import knows it, else the one in code. The file column links to the line that declares each resource.

- [Compute](#compute): 1
- [Databases](#databases): 2
- [Storage](#storage): 1
- [Security and identity](#security-and-identity): 5
- [Management and governance](#management-and-governance): 1

## Compute

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.api.google_cloud_run_v2_service.this` | `orders-api` | `google_cloud_run_v2_service` | [`modules/gcp-run/main.tf:1`](../../../modules/gcp-run/main.tf#L1) | - | - | - |

## Databases

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.sql.google_sql_database.orders` | `orders` | `google_sql_database` | [`modules/gcp-sql/main.tf:45`](../../../modules/gcp-sql/main.tf#L45) | - | - | - |
| `module.sql.google_sql_database_instance.this` | `orders-prod` | `google_sql_database_instance` | [`modules/gcp-sql/main.tf:1`](../../../modules/gcp-sql/main.tf#L1) | - | - | - |

References:

- `module.sql.google_sql_database.orders`: uses `module.sql.google_sql_database_instance.this`
- `module.sql.google_sql_database_instance.this`: used by `module.sql.google_sql_database.orders`

## Storage

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.exports.google_storage_bucket.this` | `acme-orders-prod-exports` | `google_storage_bucket` | [`modules/gcp-bucket/main.tf:1`](../../../modules/gcp-bucket/main.tf#L1) | - | - | - |

## Security and identity

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `google_kms_crypto_key.data` | `orders-data` | `google_kms_crypto_key` | [`envs/gcp-prod/main.tf:30`](../../../envs/gcp-prod/main.tf#L30) | - | - | - |
| `google_kms_key_ring.orders` | `orders-prod` | `google_kms_key_ring` | [`envs/gcp-prod/main.tf:23`](../../../envs/gcp-prod/main.tf#L23) | - | - | - |
| `google_secret_manager_secret.payment_api_key` | `payment-provider-api-key` | `google_secret_manager_secret` | [`envs/gcp-prod/main.tf:48`](../../../envs/gcp-prod/main.tf#L48) | - | - | - |
| `google_secret_manager_secret_iam_member.api_reads_key` | - | `google_secret_manager_secret_iam_member` | [`envs/gcp-prod/main.tf:67`](../../../envs/gcp-prod/main.tf#L67) | - | - | - |
| `google_service_account.api` | `orders-api` | `google_service_account` | [`envs/gcp-prod/main.tf:41`](../../../envs/gcp-prod/main.tf#L41) | - | - | - |

References:

- `google_kms_crypto_key.data`: uses `google_kms_key_ring.orders`; used by `google_secret_manager_secret.payment_api_key`, `module.exports`, `module.sql`
- `google_kms_key_ring.orders`: uses `google_project_service.apis`; used by `google_kms_crypto_key.data`
- `google_secret_manager_secret.payment_api_key`: uses `google_kms_crypto_key.data`, `google_project_service.apis`; used by `google_secret_manager_secret_iam_member.api_reads_key`, `module.api`
- `google_secret_manager_secret_iam_member.api_reads_key`: uses `google_secret_manager_secret.payment_api_key`, `google_service_account.api`
- `google_service_account.api`: uses `google_project_service.apis`; used by `google_secret_manager_secret_iam_member.api_reads_key`, `module.api`

## Management and governance

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `google_project_service.apis` | - | `google_project_service` | [`envs/gcp-prod/main.tf:10`](../../../envs/gcp-prod/main.tf#L10) | - | - | - |

References:

- `google_project_service.apis`: used by `google_kms_key_ring.orders`, `google_secret_manager_secret.payment_api_key`, `google_service_account.api`, `module.api` and 1 more

## Not brought into code

Nothing is recorded as left out of code.
