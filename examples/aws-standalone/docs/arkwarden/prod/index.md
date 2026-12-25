# Start here: `prod`

Purpose: Not recorded

## Documents

- [Architecture overview](architecture.md)
- [Resource catalogue](catalogue.md)
- [Delivery](delivery.md)
- [Network](network.md)
- [Access](access.md)
- [Monitoring](monitoring.md)
- [Maintenance calendar](maintenance.md)
- [Control mapping](controls.md)
- Runbooks
  - [Renew a certificate](runbooks/cert-renew.md)
  - [Restore a managed database](runbooks/db-restore.md)
  - [Change a DNS record](runbooks/dns-change.md)
  - [Rotate an encryption key](runbooks/key-rotate.md)
  - [Decommission a resource](runbooks/resource-decommission.md)
  - [Rotate a secret](runbooks/secret-rotate.md)
  - [Diagnose a failing service](runbooks/service-diagnose.md)
  - [Restart a service](runbooks/service-restart.md)
  - [Scale a service](runbooks/service-scale.md)
  - [Recover Terraform state](runbooks/state-recover.md)
  - [Restore objects in storage](runbooks/storage-restore.md)

Runbooks are written for some resource types only: a resource with none is still in the [resource catalogue](catalogue.md). [What the runbooks cover](controls.md#what-the-runbooks-cover) lists those types.

## Ownership and support

- Owner: Not recorded
- Escalation: Not recorded
- Support hours: Not recorded
- Last review: Not recorded
- Review every: Not recorded
- Access requests: Not recorded
- Emergency access accounts: Not recorded
- Decision records: Not recorded

## Critical resources

Not recorded

## Recovery targets

| Resource | RTO | RPO | Last tested | Result |
| --- | --- | --- | --- | --- |
| `module.database.aws_db_instance.this` | Not recorded | Not recorded | Not recorded | Not recorded |
| `module.storage.aws_s3_bucket.this` | Not recorded | Not recorded | Not recorded | Not recorded |

## Vendors

Not recorded

## Not recorded

24 facts are not recorded. Add them to `arkwarden-runbooks.yaml` at the root of the repository (`arkwarden-runbooks init` writes a first one).

- Purpose
- Owner
- Escalation
- Support hours
- Last review of these documents
- How often to review these documents
- How to request access
- Emergency access accounts
- Decision records
- Critical resources
- Recovery of `module.database.aws_db_instance.this`: RTO, RPO, last test, test result
- Recovery of `module.storage.aws_s3_bucket.this`: RTO, RPO, last test, test result
- Vendors
- Last test of the `db-restore` procedure
- Last test of the `storage-restore` procedure
- Last test of the `secret-rotate` procedure
- Last test of the `key-rotate` procedure
- Last test of the `cert-renew` procedure
- Last test of the `service-scale` procedure
- Last test of the `state-recover` procedure
- Last test of the `service-diagnose` procedure
- Last test of the `service-restart` procedure
- Last test of the `dns-change` procedure
- Last test of the `resource-decommission` procedure
