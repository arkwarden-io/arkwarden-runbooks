# Start here: `production`

Purpose: Order intake and fulfilment for the online shop

## Documents

- [Architecture overview](architecture.md)
- [Resource catalogue](catalogue.md)
- [Delivery](delivery.md)
- [Access](access.md)
- [Monitoring](monitoring.md)
- [Maintenance calendar](maintenance.md)
- [Control mapping](controls.md)
- Runbooks
  - [Renew a certificate](runbooks/cert-renew.md)
  - [Restore a managed database](runbooks/db-restore.md)
  - [Rotate an encryption key](runbooks/key-rotate.md)
  - [Fail over to another region](runbooks/region-failover.md)
  - [Decommission a resource](runbooks/resource-decommission.md)
  - [Rotate a secret](runbooks/secret-rotate.md)
  - [Diagnose a failing service](runbooks/service-diagnose.md)
  - [Restart a service](runbooks/service-restart.md)
  - [Scale a service](runbooks/service-scale.md)
  - [Recover Terraform state](runbooks/state-recover.md)
  - [Restore objects in storage](runbooks/storage-restore.md)

Runbooks are written for some resource types only: a resource with none is still in the [resource catalogue](catalogue.md). [What the runbooks cover](controls.md#what-the-runbooks-cover) lists those types.

## Ownership and support

- Owner: payments-platform
- Escalation:
  - On-call engineer: https://example.com/oncall
  - Head of platform: platform-lead@example.com
- Support hours: Monday to Friday, 08:00 to 18:00 UK time; on call outside them
- Last review: 2026-12-01
- Review every: 90d
- Access requests: Raise a ticket in the platform queue
- Emergency access accounts:
  - Break-glass role: The head of platform holds it
- Decision records: docs/decisions in this repository

## Critical resources

- `aws_ecs_service.api`
- `module.database.aws_db_instance.this`

## Recovery targets

| Resource | RTO | RPO | Last tested | Result |
| --- | --- | --- | --- | --- |
| `aws_db_instance.replica` | Not recorded | Not recorded | Not recorded | Not recorded |
| `aws_ecs_service.api` | Not recorded | Not recorded | Not recorded | Not recorded |
| `aws_s3_bucket.assets` | 1h | 0 | 2026-10-05 | passed |
| `aws_s3_bucket.assets_dr` | Not recorded | Not recorded | Not recorded | Not recorded |
| `module.database.aws_db_instance.this` | 4h | 15m | 2026-11-10 | passed |

## Vendors

| Vendor | Support | Renews |
| --- | --- | --- |
| Example Payments | https://example.com/support | 2027-06-30 |

## Not recorded

9 facts are not recorded. Add them to `arkwarden-runbooks.yaml` at the root of the repository (`arkwarden-runbooks init` writes a first one).

- Recovery of `aws_db_instance.replica`: RTO, RPO, last test, test result
- Recovery of `aws_ecs_service.api`: RTO, RPO, last test, test result
- Recovery of `aws_s3_bucket.assets_dr`: RTO, RPO, last test, test result
- Last test of the `secret-rotate` procedure
- Last test of the `key-rotate` procedure
- Last test of the `cert-renew` procedure
- Last test of the `service-scale` procedure
- Last test of the `service-diagnose` procedure
- Last test of the `service-restart` procedure
