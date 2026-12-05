# Resource catalogue: `azure-prod`

17 resources in code, in 6 service areas. The file column links to the line that declares each resource.

- [Containers](#containers): 2
- [Databases](#databases): 3
- [Storage](#storage): 2
- [Networking](#networking): 5
- [Security and identity](#security-and-identity): 4
- [Management and governance](#management-and-governance): 1

## Containers

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.aks.azurerm_kubernetes_cluster.this` | `azurerm_kubernetes_cluster` | [`modules/azure-aks/main.tf:1`](../../../modules/azure-aks/main.tf#L1) | `module.aks` | - | - | - |
| `module.aks.azurerm_kubernetes_cluster_node_pool.workload` | `azurerm_kubernetes_cluster_node_pool` | [`modules/azure-aks/main.tf:50`](../../../modules/azure-aks/main.tf#L50) | `module.aks` | - | - | - |

## Databases

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.postgres.azurerm_postgresql_flexible_server.this` | `azurerm_postgresql_flexible_server` | [`modules/azure-postgres/main.tf:1`](../../../modules/azure-postgres/main.tf#L1) | `module.postgres` | - | - | - |
| `module.postgres.azurerm_postgresql_flexible_server_configuration.log_min_duration` | `azurerm_postgresql_flexible_server_configuration` | [`modules/azure-postgres/main.tf:43`](../../../modules/azure-postgres/main.tf#L43) | `module.postgres` | - | - | - |
| `module.postgres.azurerm_postgresql_flexible_server_database.orders` | `azurerm_postgresql_flexible_server_database` | [`modules/azure-postgres/main.tf:36`](../../../modules/azure-postgres/main.tf#L36) | `module.postgres` | - | - | - |

## Storage

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.storage.azurerm_storage_account.this` | `azurerm_storage_account` | [`modules/azure-storage/main.tf:1`](../../../modules/azure-storage/main.tf#L1) | `module.storage` | - | - | - |
| `module.storage.azurerm_storage_container.exports` | `azurerm_storage_container` | [`modules/azure-storage/main.tf:29`](../../../modules/azure-storage/main.tf#L29) | `module.storage` | - | - | - |

## Networking

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `azurerm_private_dns_zone.postgres` | `azurerm_private_dns_zone` | [`envs/azure-prod/main.tf:49`](../../../envs/azure-prod/main.tf#L49) | - | - | - | - |
| `azurerm_private_dns_zone_virtual_network_link.postgres` | `azurerm_private_dns_zone_virtual_network_link` | [`envs/azure-prod/main.tf:56`](../../../envs/azure-prod/main.tf#L56) | - | - | - | - |
| `azurerm_subnet.aks` | `azurerm_subnet` | [`envs/azure-prod/main.tf:26`](../../../envs/azure-prod/main.tf#L26) | - | - | - | - |
| `azurerm_subnet.postgres` | `azurerm_subnet` | [`envs/azure-prod/main.tf:33`](../../../envs/azure-prod/main.tf#L33) | - | - | - | - |
| `azurerm_virtual_network.this` | `azurerm_virtual_network` | [`envs/azure-prod/main.tf:17`](../../../envs/azure-prod/main.tf#L17) | - | - | - | - |

## Security and identity

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `azurerm_key_vault.this` | `azurerm_key_vault` | [`envs/azure-prod/main.tf:64`](../../../envs/azure-prod/main.tf#L64) | - | - | - | - |
| `azurerm_key_vault_key.data` | `azurerm_key_vault_key` | [`envs/azure-prod/main.tf:105`](../../../envs/azure-prod/main.tf#L105) | - | - | - | - |
| `azurerm_key_vault_secret.payment_api_key` | `azurerm_key_vault_secret` | [`envs/azure-prod/main.tf:90`](../../../envs/azure-prod/main.tf#L90) | - | - | - | - |
| `azurerm_role_assignment.secret_officer` | `azurerm_role_assignment` | [`envs/azure-prod/main.tf:83`](../../../envs/azure-prod/main.tf#L83) | - | - | - | - |

## Management and governance

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `azurerm_resource_group.this` | `azurerm_resource_group` | [`envs/azure-prod/main.tf:10`](../../../envs/azure-prod/main.tf#L10) | - | - | - | - |

## Not brought into code

Nothing is recorded as left out of code.
