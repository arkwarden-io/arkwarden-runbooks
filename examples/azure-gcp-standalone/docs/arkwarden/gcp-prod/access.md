# Access: `gcp-prod`

The identities, secret stores, keys and certificates the code of `gcp-prod` declares, each with what refers to it in the code. What was made by hand is not here.

## Roles and service identities

Who the software and the pipelines act as. Nothing rotates a role: review what it may do and whether it is still used.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `google_service_account.api` | `google_service_account` | [`envs/gcp-prod/main.tf:41`](../../../envs/gcp-prod/main.tf#L41) | `google_secret_manager_secret_iam_member.api_reads_key` and `module.api.google_cloud_run_v2_service.this` |

```sh
gcloud projects get-iam-policy <PROJECT_ID>
```

## Secret stores

The commands list what each store holds, never a value.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `google_secret_manager_secret.payment_api_key` | `google_secret_manager_secret` | [`envs/gcp-prod/main.tf:48`](../../../envs/gcp-prod/main.tf#L48) | `google_secret_manager_secret_iam_member.api_reads_key` and `module.api.google_cloud_run_v2_service.this` | [`secret-rotate`](runbooks/secret-rotate.md) |

```sh
gcloud secrets list --project <PROJECT_ID>
```

## Encryption keys

A key with no procedure is listed with a dash.

| Address | Type | Declared in | Referred to by | Procedure |
| --- | --- | --- | --- | --- |
| `google_kms_crypto_key.data` | `google_kms_crypto_key` | [`envs/gcp-prod/main.tf:30`](../../../envs/gcp-prod/main.tf#L30) | `google_secret_manager_secret.payment_api_key`, `module.exports.google_storage_bucket.this` and `module.sql.google_sql_database_instance.this` | [`key-rotate`](runbooks/key-rotate.md) |

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<PROJECT_ID>` | Google Cloud project ID; the model does not carry one for this resource. |
