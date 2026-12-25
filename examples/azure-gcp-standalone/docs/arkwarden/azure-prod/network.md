# Network: `azure-prod`

The network resources the code of `azure-prod` declares, each with what refers to it in the code.

## Networks

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `azurerm_virtual_network.this` | `azurerm_virtual_network` | [`envs/azure-prod/main.tf:17`](../../../envs/azure-prod/main.tf#L17) | `azurerm_private_dns_zone_virtual_network_link.postgres`, `azurerm_subnet.aks` and `azurerm_subnet.postgres` |

## Subnets

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `azurerm_subnet.aks` | `azurerm_subnet` | [`envs/azure-prod/main.tf:26`](../../../envs/azure-prod/main.tf#L26) | `module.aks.azurerm_kubernetes_cluster.this` and `module.aks.azurerm_kubernetes_cluster_node_pool.workload` |
| `azurerm_subnet.postgres` | `azurerm_subnet` | [`envs/azure-prod/main.tf:33`](../../../envs/azure-prod/main.tf#L33) | `module.postgres.azurerm_postgresql_flexible_server.this` |

## DNS zones

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `azurerm_private_dns_zone.postgres` | `azurerm_private_dns_zone` | [`envs/azure-prod/main.tf:49`](../../../envs/azure-prod/main.tf#L49) | `azurerm_private_dns_zone_virtual_network_link.postgres` and `module.postgres.azurerm_postgresql_flexible_server.this` |

## Address ranges and live settings

The documents hold no address range. These commands only read.

```sh
az network vnet list --subscription <SUBSCRIPTION_ID> --query "[].{name:name,group:resourceGroup,ranges:addressSpace.addressPrefixes}" --output yaml
az network vnet subnet list --subscription <SUBSCRIPTION_ID> --resource-group <RESOURCE_GROUP> --vnet-name <VNET_NAME> --output table
az network private-dns zone list --subscription <SUBSCRIPTION_ID> --output table
```

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<SUBSCRIPTION_ID>` | Azure subscription ID or name; the model does not carry one for this resource. |
| `<VNET_NAME>` | Name of the virtual network. |
