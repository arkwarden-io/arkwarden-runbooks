# Monitoring: `gcp-prod`

What the code of `gcp-prod` declares to watch it. An alarm made by hand, or by another repository, is not seen here.

## Alarms

No alarm is declared for `gcp-prod`.

## Databases and services with no alarm

No alarm in the code refers to these. An alarm that names one as plain text, not by a Terraform reference, is not matched.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.api.google_cloud_run_v2_service.this` | `google_cloud_run_v2_service` | [`modules/gcp-run/main.tf:1`](../../../modules/gcp-run/main.tf#L1) | - |
| `module.sql.google_sql_database_instance.this` | `google_sql_database_instance` | [`modules/gcp-sql/main.tf:1`](../../../modules/gcp-sql/main.tf#L1) | `module.sql.google_sql_database.orders` |
