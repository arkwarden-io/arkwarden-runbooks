# Control mapping: `production`

This page maps the runbooks and resources of this environment to the controls they provide evidence for. It maps evidence; it is not a compliance assessment. Whether a control is met depends on how the procedures are run and tested, on the wider organisation and on the entity's own risk assessment, none of which this page can show.

## NIS2 Directive (EU) 2022/2555, Article 21(2)

### Art. 21(2)(b): Incident handling

- [`service-diagnose`](runbooks/service-diagnose.md): `aws_ecs_service.api`

### Art. 21(2)(c): Business continuity, such as backup management and disaster recovery, and crisis management

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`
- [`service-scale`](runbooks/service-scale.md): `aws_ecs_service.api`
- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`
- [`state-recover`](runbooks/state-recover.md): every resource of the environment (28)

### Art. 21(2)(h): Policies and procedures regarding the use of cryptography and, where appropriate, encryption

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.main`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.api`

### Art. 21(2)(i): Human resources security, access control policies and asset management

- [`secret-rotate`](runbooks/secret-rotate.md): `aws_secretsmanager_secret.api_key`
- [`resource-decommission`](runbooks/resource-decommission.md): `aws_db_instance.replica`, `aws_ecs_service.api`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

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

### Art. 9(4)(e): Protection and prevention (ICT change management)

- [`resource-decommission`](runbooks/resource-decommission.md): `aws_db_instance.replica`, `aws_ecs_service.api`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

### Art. 11: Response and recovery

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`
- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`
- [`state-recover`](runbooks/state-recover.md): every resource of the environment (28)
- [`service-restart`](runbooks/service-restart.md): `aws_ecs_service.api`

### Art. 12: Backup policies and procedures, restoration and recovery procedures and methods

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`
- [`state-recover`](runbooks/state-recover.md): every resource of the environment (28)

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
- [`state-recover`](runbooks/state-recover.md): every resource of the environment (28)

### A.5.37: Documented operating procedures

- [`service-diagnose`](runbooks/service-diagnose.md): `aws_ecs_service.api`
- [`service-restart`](runbooks/service-restart.md): `aws_ecs_service.api`

### A.8.6: Capacity management

- [`service-scale`](runbooks/service-scale.md): `aws_ecs_service.api`

### A.8.13: Information backup

- [`db-restore`](runbooks/db-restore.md): `aws_db_instance.replica`, `module.database.aws_db_instance.this`
- [`storage-restore`](runbooks/storage-restore.md): `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`
- [`state-recover`](runbooks/state-recover.md): every resource of the environment (28)

### A.8.14: Redundancy of information processing facilities

- [`region-failover`](runbooks/region-failover.md): `aws_db_instance.replica`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

### A.8.24: Use of cryptography

- [`key-rotate`](runbooks/key-rotate.md): `aws_kms_key.main`
- [`cert-renew`](runbooks/cert-renew.md): `aws_acm_certificate.api`

### A.8.32: Change management

- [`resource-decommission`](runbooks/resource-decommission.md): `aws_db_instance.replica`, `aws_ecs_service.api`, `aws_s3_bucket.assets`, `aws_s3_bucket.assets_dr`, `module.database.aws_db_instance.this`

## What the runbooks cover

Runbooks exist for these resource types only. region-failover applies to a type of db-restore, storage-restore, secret-rotate, key-rotate, cert-renew or service-scale that has resources in two or more regions. state-recover applies to every root module.

- `db-restore`: `aws_db_instance`, `aws_rds_cluster`, `azurerm_mssql_database`, `azurerm_mysql_flexible_server`, `azurerm_postgresql_flexible_server`, `google_sql_database_instance`
- `storage-restore`: `aws_s3_bucket`, `azurerm_storage_account`, `google_storage_bucket`
- `secret-rotate`: `aws_secretsmanager_secret`, `azurerm_key_vault_secret`, `google_secret_manager_secret`
- `key-rotate`: `aws_kms_key`, `azurerm_key_vault_key`, `google_kms_crypto_key`
- `cert-renew`: `aws_acm_certificate`, `azurerm_app_service_certificate`, `azurerm_app_service_managed_certificate`, `google_certificate_manager_certificate`, `google_compute_managed_ssl_certificate`
- `service-scale`: `aws_autoscaling_group`, `aws_ecs_service`, `azurerm_app_service_plan`, `azurerm_kubernetes_cluster`, `azurerm_kubernetes_cluster_node_pool`, `azurerm_service_plan`, `google_cloud_run_service`, `google_cloud_run_v2_service`, `google_container_cluster`, `google_container_node_pool`
- `data-restore`: `aws_docdb_cluster`, `aws_dynamodb_table`, `aws_ebs_volume`, `aws_efs_file_system`, `aws_elasticache_cluster`, `aws_elasticache_replication_group`, `aws_neptune_cluster`, `aws_opensearch_domain`, `aws_redshift_cluster`, `azurerm_cosmosdb_account`, `azurerm_managed_disk`, `azurerm_mssql_managed_instance`, `azurerm_redis_cache`, `google_alloydb_cluster`, `google_bigquery_dataset`, `google_bigtable_instance`, `google_compute_disk`, `google_filestore_instance`, `google_firestore_database`, `google_redis_instance`, `google_spanner_instance`
- `service-diagnose`: `aws_alb`, `aws_autoscaling_group`, `aws_ecs_service`, `aws_eks_cluster`, `aws_instance`, `aws_lambda_function`, `aws_lb`, `aws_lb_target_group`, `azurerm_container_app`, `azurerm_kubernetes_cluster`, `azurerm_linux_function_app`, `azurerm_linux_virtual_machine`, `azurerm_linux_virtual_machine_scale_set`, `azurerm_linux_web_app`, `azurerm_windows_function_app`, `azurerm_windows_virtual_machine`, `azurerm_windows_virtual_machine_scale_set`, `azurerm_windows_web_app`, `google_cloud_run_service`, `google_cloud_run_v2_service`, `google_cloudfunctions2_function`, `google_compute_instance`, `google_compute_instance_group_manager`, `google_compute_region_instance_group_manager`, `google_container_cluster`
- `service-restart`: `aws_autoscaling_group`, `aws_ecs_service`, `aws_eks_cluster`, `aws_instance`, `azurerm_container_app`, `azurerm_kubernetes_cluster`, `azurerm_linux_function_app`, `azurerm_linux_virtual_machine`, `azurerm_linux_virtual_machine_scale_set`, `azurerm_linux_web_app`, `azurerm_windows_function_app`, `azurerm_windows_virtual_machine`, `azurerm_windows_virtual_machine_scale_set`, `azurerm_windows_web_app`, `google_cloud_run_service`, `google_cloud_run_v2_service`, `google_compute_instance`, `google_compute_instance_group_manager`, `google_compute_region_instance_group_manager`, `google_container_cluster`
- `dns-change`: `aws_route53_record`, `aws_route53_zone`, `azurerm_dns_a_record`, `azurerm_dns_aaaa_record`, `azurerm_dns_caa_record`, `azurerm_dns_cname_record`, `azurerm_dns_mx_record`, `azurerm_dns_ns_record`, `azurerm_dns_ptr_record`, `azurerm_dns_srv_record`, `azurerm_dns_txt_record`, `azurerm_dns_zone`, `azurerm_private_dns_a_record`, `azurerm_private_dns_aaaa_record`, `azurerm_private_dns_cname_record`, `azurerm_private_dns_mx_record`, `azurerm_private_dns_ptr_record`, `azurerm_private_dns_srv_record`, `azurerm_private_dns_txt_record`, `azurerm_private_dns_zone`, `google_dns_managed_zone`, `google_dns_record_set`
- `resource-decommission`: `aws_autoscaling_group`, `aws_db_instance`, `aws_docdb_cluster`, `aws_dynamodb_table`, `aws_ebs_volume`, `aws_ecs_service`, `aws_efs_file_system`, `aws_elasticache_cluster`, `aws_elasticache_replication_group`, `aws_instance`, `aws_lambda_function`, `aws_neptune_cluster`, `aws_opensearch_domain`, `aws_rds_cluster`, `aws_redshift_cluster`, `aws_s3_bucket`, `azurerm_container_app`, `azurerm_cosmosdb_account`, `azurerm_linux_function_app`, `azurerm_linux_virtual_machine`, `azurerm_linux_web_app`, `azurerm_managed_disk`, `azurerm_mssql_database`, `azurerm_mssql_managed_instance`, `azurerm_mysql_flexible_server`, `azurerm_postgresql_flexible_server`, `azurerm_redis_cache`, `azurerm_storage_account`, `azurerm_windows_function_app`, `azurerm_windows_virtual_machine`, `azurerm_windows_web_app`, `google_alloydb_cluster`, `google_bigquery_dataset`, `google_bigtable_instance`, `google_cloud_run_service`, `google_cloud_run_v2_service`, `google_compute_disk`, `google_compute_instance`, `google_filestore_instance`, `google_firestore_database`, `google_redis_instance`, `google_spanner_instance`, `google_sql_database_instance`, `google_storage_bucket`
