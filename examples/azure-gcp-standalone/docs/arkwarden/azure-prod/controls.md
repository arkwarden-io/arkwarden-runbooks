# Control mapping: `azure-prod`

This page maps the runbooks and resources of this environment to the controls they provide evidence for. It maps evidence; it is not a compliance assessment. Whether a control is met depends on how the procedures are run and tested, on the wider organisation and on the entity's own risk assessment, none of which this page can show.

## NIS2 Directive (EU) 2022/2555, Article 21(2)

### Art. 21(2)(c): Business continuity, such as backup management and disaster recovery, and crisis management

- [`db-restore`](runbooks/db-restore.md): `module.postgres.azurerm_postgresql_flexible_server.this`
- [`storage-restore`](runbooks/storage-restore.md): `module.storage.azurerm_storage_account.this`
- [`service-scale`](runbooks/service-scale.md): `module.aks.azurerm_kubernetes_cluster.this`, `module.aks.azurerm_kubernetes_cluster_node_pool.workload`

### Art. 21(2)(h): Policies and procedures regarding the use of cryptography and, where appropriate, encryption

- [`key-rotate`](runbooks/key-rotate.md): `azurerm_key_vault_key.data`

### Art. 21(2)(i): Human resources security, access control policies and asset management

- [`secret-rotate`](runbooks/secret-rotate.md): `azurerm_key_vault_secret.payment_api_key`

## DORA Regulation (EU) 2022/2554

### Art. 7(c): ICT systems, protocols and tools (sufficient capacity to deal with peak volumes)

- [`service-scale`](runbooks/service-scale.md): `module.aks.azurerm_kubernetes_cluster.this`, `module.aks.azurerm_kubernetes_cluster_node_pool.workload`

### Art. 9(4)(c): Protection and prevention (limit access to information assets and ICT assets to what is required)

- [`secret-rotate`](runbooks/secret-rotate.md): `azurerm_key_vault_secret.payment_api_key`

### Art. 9(4)(d): Protection and prevention (strong authentication mechanisms and protection of cryptographic keys)

- [`secret-rotate`](runbooks/secret-rotate.md): `azurerm_key_vault_secret.payment_api_key`
- [`key-rotate`](runbooks/key-rotate.md): `azurerm_key_vault_key.data`

### Art. 11: Response and recovery

- [`db-restore`](runbooks/db-restore.md): `module.postgres.azurerm_postgresql_flexible_server.this`
- [`storage-restore`](runbooks/storage-restore.md): `module.storage.azurerm_storage_account.this`

### Art. 12: Backup policies and procedures, restoration and recovery procedures and methods

- [`db-restore`](runbooks/db-restore.md): `module.postgres.azurerm_postgresql_flexible_server.this`
- [`storage-restore`](runbooks/storage-restore.md): `module.storage.azurerm_storage_account.this`

## Cyber Resilience Act, Regulation (EU) 2024/2847, Annex I

The Regulation binds manufacturers of products with digital elements: these rows apply where this environment hosts such a product.

### Annex I, Part I, (2)(d): Protection from unauthorised access by appropriate control mechanisms

- [`secret-rotate`](runbooks/secret-rotate.md): `azurerm_key_vault_secret.payment_api_key`

### Annex I, Part I, (2)(e): Protect the confidentiality of stored, transmitted or otherwise processed data, such as by encrypting

- [`key-rotate`](runbooks/key-rotate.md): `azurerm_key_vault_key.data`

### Annex I, Part I, (2)(f): Protect the integrity of stored, transmitted or otherwise processed data

- [`storage-restore`](runbooks/storage-restore.md): `module.storage.azurerm_storage_account.this`

### Annex I, Part I, (2)(h): Protect the availability of essential and basic functions, also after an incident

- [`db-restore`](runbooks/db-restore.md): `module.postgres.azurerm_postgresql_flexible_server.this`
- [`service-scale`](runbooks/service-scale.md): `module.aks.azurerm_kubernetes_cluster.this`, `module.aks.azurerm_kubernetes_cluster_node_pool.workload`

## ISO/IEC 27001:2022, Annex A

### A.5.17: Authentication information

- [`secret-rotate`](runbooks/secret-rotate.md): `azurerm_key_vault_secret.payment_api_key`

### A.5.30: ICT readiness for business continuity

- [`db-restore`](runbooks/db-restore.md): `module.postgres.azurerm_postgresql_flexible_server.this`
- [`storage-restore`](runbooks/storage-restore.md): `module.storage.azurerm_storage_account.this`

### A.8.6: Capacity management

- [`service-scale`](runbooks/service-scale.md): `module.aks.azurerm_kubernetes_cluster.this`, `module.aks.azurerm_kubernetes_cluster_node_pool.workload`

### A.8.13: Information backup

- [`db-restore`](runbooks/db-restore.md): `module.postgres.azurerm_postgresql_flexible_server.this`
- [`storage-restore`](runbooks/storage-restore.md): `module.storage.azurerm_storage_account.this`

### A.8.24: Use of cryptography

- [`key-rotate`](runbooks/key-rotate.md): `azurerm_key_vault_key.data`
