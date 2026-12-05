# Architecture overview: `azure-prod`

`azure-prod` is an Azure environment: 17 resources and 3 module calls, declared in 1 root module (`envs/azure-prod`). By service area it is mostly Networking (5), Security and identity (4) and Databases (3).

## What it contains

- **Containers** (2): `azurerm_kubernetes_cluster` (1) and `azurerm_kubernetes_cluster_node_pool` (1)
- **Databases** (3): `azurerm_postgresql_flexible_server` (1), `azurerm_postgresql_flexible_server_configuration` (1) and `azurerm_postgresql_flexible_server_database` (1)
- **Storage** (2): `azurerm_storage_account` (1) and `azurerm_storage_container` (1)
- **Networking** (5): `azurerm_subnet` (2), `azurerm_private_dns_zone` (1), `azurerm_private_dns_zone_virtual_network_link` (1) and `azurerm_virtual_network` (1)
- **Security and identity** (4): `azurerm_key_vault` (1), `azurerm_key_vault_key` (1), `azurerm_key_vault_secret` (1) and `azurerm_role_assignment` (1)
- **Management and governance** (1): `azurerm_resource_group` (1)

## Roots

- `envs/azure-prod`: 17 resources, 3 module calls

## Accounts and regions

Neither the Terraform nor the inventory names an account or region for these resources.

## Module calls

| Module | Source | Version | Resources | Declared in |
| --- | --- | --- | --- | --- |
| `module.aks` | `../../modules/azure-aks` | local | 2 | [`envs/azure-prod/main.tf:148`](../../../envs/azure-prod/main.tf#L148) |
| `module.postgres` | `../../modules/azure-postgres` | local | 3 | [`envs/azure-prod/main.tf:124`](../../../envs/azure-prod/main.tf#L124) |
| `module.storage` | `../../modules/azure-storage` | local | 2 | [`envs/azure-prod/main.tf:139`](../../../envs/azure-prod/main.tf#L139) |

## How the pieces connect

Square boxes are module calls. Rounded boxes are the resources a root declares directly, grouped by service area. An arrow means the first references the second.

```mermaid
flowchart LR
  n1["module.aks<br/>2 resources"]
  n2["module.postgres<br/>3 resources"]
  n3["module.storage<br/>2 resources"]
  n4(["Management and governance<br/>1 resource"])
  n5(["Networking<br/>5 resources"])
  n6(["Security and identity<br/>4 resources"])
  n1 --> n4
  n1 --> n5
  n2 --> n4
  n2 --> n5
  n3 --> n4
  n5 --> n4
  n6 --> n4
```

## Main dependencies

- The Management and governance resources are referenced by `module.aks`, `module.postgres`, `module.storage`, the Networking resources and the Security and identity resources.
- The Networking resources are referenced by `module.aks` and `module.postgres`.

