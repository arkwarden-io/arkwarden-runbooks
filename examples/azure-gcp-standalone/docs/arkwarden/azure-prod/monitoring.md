# Monitoring: `azure-prod`

What the code of `azure-prod` declares to watch it. An alarm made by hand, or by another repository, is not seen here.

## Alarms

No alarm is declared for `azure-prod`.

## Databases and services with no alarm

No alarm in the code refers to these. An alarm that names one as plain text, not by a Terraform reference, is not matched.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.aks.azurerm_kubernetes_cluster.this` | `azurerm_kubernetes_cluster` | [`modules/azure-aks/main.tf:1`](../../../modules/azure-aks/main.tf#L1) | `module.aks.azurerm_kubernetes_cluster_node_pool.workload` |
| `module.postgres.azurerm_postgresql_flexible_server.this` | `azurerm_postgresql_flexible_server` | [`modules/azure-postgres/main.tf:1`](../../../modules/azure-postgres/main.tf#L1) | `module.postgres.azurerm_postgresql_flexible_server_configuration.log_min_duration` and `module.postgres.azurerm_postgresql_flexible_server_database.orders` |
