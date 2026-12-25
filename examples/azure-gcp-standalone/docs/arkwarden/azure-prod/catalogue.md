# Resource catalogue: `azure-prod`

17 resources in code, in 6 service areas. The name is the one in the cloud where the import knows it, else the one in code. The file column links to the line that declares each resource.

- [Containers](#containers): 2
- [Databases](#databases): 3
- [Storage](#storage): 2
- [Networking](#networking): 5
- [Security and identity](#security-and-identity): 4
- [Management and governance](#management-and-governance): 1

## Containers

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.aks.azurerm_kubernetes_cluster.this` | `aks-orders-prod-uks` | `azurerm_kubernetes_cluster` | [`modules/azure-aks/main.tf:1`](../../../modules/azure-aks/main.tf#L1) | - | - | - |
| `module.aks.azurerm_kubernetes_cluster_node_pool.workload` | `workload` | `azurerm_kubernetes_cluster_node_pool` | [`modules/azure-aks/main.tf:50`](../../../modules/azure-aks/main.tf#L50) | - | - | - |

References:

- `module.aks.azurerm_kubernetes_cluster.this`: used by `module.aks.azurerm_kubernetes_cluster_node_pool.workload`
- `module.aks.azurerm_kubernetes_cluster_node_pool.workload`: uses `module.aks.azurerm_kubernetes_cluster.this`

## Databases

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.postgres.azurerm_postgresql_flexible_server.this` | `psql-orders-prod-uks` | `azurerm_postgresql_flexible_server` | [`modules/azure-postgres/main.tf:1`](../../../modules/azure-postgres/main.tf#L1) | - | - | - |
| `module.postgres.azurerm_postgresql_flexible_server_configuration.log_min_duration` | `log_min_duration_statement` | `azurerm_postgresql_flexible_server_configuration` | [`modules/azure-postgres/main.tf:43`](../../../modules/azure-postgres/main.tf#L43) | - | - | - |
| `module.postgres.azurerm_postgresql_flexible_server_database.orders` | `orders` | `azurerm_postgresql_flexible_server_database` | [`modules/azure-postgres/main.tf:36`](../../../modules/azure-postgres/main.tf#L36) | - | - | - |

References:

- `module.postgres.azurerm_postgresql_flexible_server.this`: used by `module.postgres.azurerm_postgresql_flexible_server_configuration.log_min_duration`, `module.postgres.azurerm_postgresql_flexible_server_database.orders`
- `module.postgres.azurerm_postgresql_flexible_server_configuration.log_min_duration`: uses `module.postgres.azurerm_postgresql_flexible_server.this`
- `module.postgres.azurerm_postgresql_flexible_server_database.orders`: uses `module.postgres.azurerm_postgresql_flexible_server.this`

## Storage

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.storage.azurerm_storage_account.this` | `storderspromduks` | `azurerm_storage_account` | [`modules/azure-storage/main.tf:1`](../../../modules/azure-storage/main.tf#L1) | - | - | - |
| `module.storage.azurerm_storage_container.exports` | `exports` | `azurerm_storage_container` | [`modules/azure-storage/main.tf:29`](../../../modules/azure-storage/main.tf#L29) | - | - | - |

References:

- `module.storage.azurerm_storage_account.this`: used by `module.storage.azurerm_storage_container.exports`
- `module.storage.azurerm_storage_container.exports`: uses `module.storage.azurerm_storage_account.this`

## Networking

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `azurerm_private_dns_zone.postgres` | `orders.private.postgres.database.azure.com` | `azurerm_private_dns_zone` | [`envs/azure-prod/main.tf:49`](../../../envs/azure-prod/main.tf#L49) | - | - | - |
| `azurerm_private_dns_zone_virtual_network_link.postgres` | `postgres` | `azurerm_private_dns_zone_virtual_network_link` | [`envs/azure-prod/main.tf:56`](../../../envs/azure-prod/main.tf#L56) | - | - | - |
| `azurerm_subnet.aks` | `snet-aks` | `azurerm_subnet` | [`envs/azure-prod/main.tf:26`](../../../envs/azure-prod/main.tf#L26) | - | - | - |
| `azurerm_subnet.postgres` | `snet-postgres` | `azurerm_subnet` | [`envs/azure-prod/main.tf:33`](../../../envs/azure-prod/main.tf#L33) | - | - | - |
| `azurerm_virtual_network.this` | `vnet-orders-prod-uks` | `azurerm_virtual_network` | [`envs/azure-prod/main.tf:17`](../../../envs/azure-prod/main.tf#L17) | - | - | - |

References:

- `azurerm_private_dns_zone.postgres`: uses `azurerm_resource_group.this`; used by `azurerm_private_dns_zone_virtual_network_link.postgres`, `module.postgres`
- `azurerm_private_dns_zone_virtual_network_link.postgres`: uses `azurerm_private_dns_zone.postgres`, `azurerm_virtual_network.this`; used by `module.postgres`
- `azurerm_subnet.aks`: uses `azurerm_resource_group.this`, `azurerm_virtual_network.this`; used by `module.aks`
- `azurerm_subnet.postgres`: uses `azurerm_resource_group.this`, `azurerm_virtual_network.this`; used by `module.postgres`
- `azurerm_virtual_network.this`: uses `azurerm_resource_group.this`; used by `azurerm_private_dns_zone_virtual_network_link.postgres`, `azurerm_subnet.aks`, `azurerm_subnet.postgres`

## Security and identity

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `azurerm_key_vault.this` | `kv-orders-prod-uks` | `azurerm_key_vault` | [`envs/azure-prod/main.tf:64`](../../../envs/azure-prod/main.tf#L64) | - | - | - |
| `azurerm_key_vault_key.data` | `orders-data` | `azurerm_key_vault_key` | [`envs/azure-prod/main.tf:105`](../../../envs/azure-prod/main.tf#L105) | - | - | - |
| `azurerm_key_vault_secret.payment_api_key` | `payment-provider-api-key` | `azurerm_key_vault_secret` | [`envs/azure-prod/main.tf:90`](../../../envs/azure-prod/main.tf#L90) | - | - | - |
| `azurerm_role_assignment.secret_officer` | - | `azurerm_role_assignment` | [`envs/azure-prod/main.tf:83`](../../../envs/azure-prod/main.tf#L83) | - | - | - |

References:

- `azurerm_key_vault.this`: uses `azurerm_resource_group.this`; used by `azurerm_key_vault_key.data`, `azurerm_key_vault_secret.payment_api_key`, `azurerm_role_assignment.secret_officer`
- `azurerm_key_vault_key.data`: uses `azurerm_key_vault.this`, `azurerm_role_assignment.secret_officer`
- `azurerm_key_vault_secret.payment_api_key`: uses `azurerm_key_vault.this`, `azurerm_role_assignment.secret_officer`
- `azurerm_role_assignment.secret_officer`: uses `azurerm_key_vault.this`; used by `azurerm_key_vault_key.data`, `azurerm_key_vault_secret.payment_api_key`

## Management and governance

| Address | Name | Type | Declared in | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `azurerm_resource_group.this` | `rg-orders-prod-uks` | `azurerm_resource_group` | [`envs/azure-prod/main.tf:10`](../../../envs/azure-prod/main.tf#L10) | - | - | - |

References:

- `azurerm_resource_group.this`: used by `azurerm_key_vault.this`, `azurerm_private_dns_zone.postgres`, `azurerm_subnet.aks`, `azurerm_subnet.postgres` and 4 more

## Not brought into code

Nothing is recorded as left out of code.
