# Control mapping: `prod`

This page maps the runbooks and resources of this environment to the controls they provide evidence for. It maps evidence; it is not a compliance assessment. Whether a control is met depends on how the procedures are run and tested, on the wider organisation and on the entity's own risk assessment, none of which this page can show.

## NIS2 Directive (EU) 2022/2555, Article 21(2)

### Art. 21(2)(c): Business continuity, such as backup management and disaster recovery, and crisis management

- [`db-restore`](runbooks/db-restore.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`
- [`service-scale`](runbooks/service-scale.md): `aws_autoscaling_group.web`
- [`region-failover`](runbooks/region-failover.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`

### Art. 21(2)(e): Security in network and information systems acquisition, development and maintenance, including vulnerability handling and disclosure

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

### Art. 21(2)(f): Policies and procedures to assess the effectiveness of cybersecurity risk-management measures

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

### Art. 21(2)(h): Policies and procedures regarding the use of cryptography and, where appropriate, encryption

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.data`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.site`

### Art. 21(2)(i): Human resources security, access control policies and asset management

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api`

## DORA Regulation (EU) 2022/2554

### Art. 7(c): ICT systems, protocols and tools (sufficient capacity to deal with peak volumes)

- [`service-scale`](runbooks/service-scale.md): `aws_autoscaling_group.web`

### Art. 9(1): Protection and prevention (continuously monitor and control the security and functioning of ICT systems)

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

### Art. 9(3)(a): Protection and prevention (ensure the security of the means of transfer of data)

- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.site`

### Art. 9(4)(c): Protection and prevention (limit access to information assets and ICT assets to what is required)

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api`

### Art. 9(4)(d): Protection and prevention (strong authentication mechanisms and protection of cryptographic keys)

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api`
- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.data`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.site`

### Art. 9(4)(e): Protection and prevention (ICT change management)

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

### Art. 11: Response and recovery

- [`db-restore`](runbooks/db-restore.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`
- [`region-failover`](runbooks/region-failover.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`

### Art. 12: Backup policies and procedures, restoration and recovery procedures and methods

- [`db-restore`](runbooks/db-restore.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`

### Art. 12(4): Backup policies and procedures, restoration and recovery procedures and methods (redundant ICT capacities)

- [`region-failover`](runbooks/region-failover.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`

## Cyber Resilience Act, Regulation (EU) 2024/2847, Annex I

The Regulation binds manufacturers of products with digital elements: these rows apply where this environment hosts such a product.

### Annex I, Part I, (2)(d): Protection from unauthorised access by appropriate control mechanisms

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api`

### Annex I, Part I, (2)(e): Protect the confidentiality of stored, transmitted or otherwise processed data, such as by encrypting

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.data`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.site`

### Annex I, Part I, (2)(f): Protect the integrity of stored, transmitted or otherwise processed data

- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`

### Annex I, Part I, (2)(h): Protect the availability of essential and basic functions, also after an incident

- [`db-restore`](runbooks/db-restore.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`
- [`service-scale`](runbooks/service-scale.md): `aws_autoscaling_group.web`
- [`region-failover`](runbooks/region-failover.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`

### Annex I, Part II, (2): Address and remediate vulnerabilities without delay

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

### Annex I, Part II, (3): Apply effective and regular tests and reviews of the security of the product

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

## ISO/IEC 27001:2022, Annex A

### A.5.17: Authentication information

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api`

### A.5.30: ICT readiness for business continuity

- [`db-restore`](runbooks/db-restore.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`
- [`region-failover`](runbooks/region-failover.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`

### A.8.6: Capacity management

- [`service-scale`](runbooks/service-scale.md): `aws_autoscaling_group.web`

### A.8.8: Management of technical vulnerabilities

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

### A.8.9: Configuration management

- [`finding-respond`](runbooks/finding-respond.md): every resource of the environment (8)

### A.8.13: Information backup

- [`db-restore`](runbooks/db-restore.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`

### A.8.14: Redundancy of information processing facilities

- [`region-failover`](runbooks/region-failover.md): `module.db.aws_db_instance.main`, `module.db.aws_db_instance.replica`

### A.8.24: Use of cryptography

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.data`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.site`
