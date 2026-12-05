# Control mapping: `production`

This page maps the runbooks and resources of this environment to the controls they provide evidence for. It maps evidence; it is not a compliance assessment. Whether a control is met depends on how the procedures are run and tested, on the wider organisation and on the entity's own risk assessment, none of which this page can show.

## NIS2 Directive (EU) 2022/2555, Article 21(2)

### Art. 21(2)(c): Business continuity, such as backup management and disaster recovery, and crisis management

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`
- [`service-scale`](runbooks/service-scale.md): `aws_ecs_service.api`
- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

### Art. 21(2)(h): Policies and procedures regarding the use of cryptography and, where appropriate, encryption

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.main`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.api`

### Art. 21(2)(i): Human resources security, access control policies and asset management

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api_key`

## DORA Regulation (EU) 2022/2554

### Art. 7(c): ICT systems, protocols and tools (sufficient capacity to deal with peak volumes)

- [`service-scale`](runbooks/service-scale.md): `aws_ecs_service.api`

### Art. 9(3)(a): Protection and prevention (ensure the security of the means of transfer of data)

- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.api`

### Art. 9(4)(c): Protection and prevention (limit access to information assets and ICT assets to what is required)

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api_key`

### Art. 9(4)(d): Protection and prevention (strong authentication mechanisms and protection of cryptographic keys)

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api_key`
- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.main`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.api`

### Art. 11: Response and recovery

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`
- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

### Art. 12: Backup policies and procedures, restoration and recovery procedures and methods

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`

### Art. 12(4): Backup policies and procedures, restoration and recovery procedures and methods (redundant ICT capacities)

- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

## Cyber Resilience Act, Regulation (EU) 2024/2847, Annex I

The Regulation binds manufacturers of products with digital elements: these rows apply where this environment hosts such a product.

### Annex I, Part I, (2)(d): Protection from unauthorised access by appropriate control mechanisms

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api_key`

### Annex I, Part I, (2)(e): Protect the confidentiality of stored, transmitted or otherwise processed data, such as by encrypting

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.main`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.api`

### Annex I, Part I, (2)(f): Protect the integrity of stored, transmitted or otherwise processed data

- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`

### Annex I, Part I, (2)(h): Protect the availability of essential and basic functions, also after an incident

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`service-scale`](runbooks/service-scale.md): `aws_ecs_service.api`
- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

## ISO/IEC 27001:2022, Annex A

### A.5.17: Authentication information

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api_key`

### A.5.30: ICT readiness for business continuity

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`
- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

### A.8.6: Capacity management

- [`service-scale`](runbooks/service-scale.md): `aws_ecs_service.api`

### A.8.13: Information backup

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`

### A.8.14: Redundancy of information processing facilities

- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

### A.8.24: Use of cryptography

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.main`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.api`
