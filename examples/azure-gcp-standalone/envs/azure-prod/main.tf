locals {
  tags = {
    environment = "prod"
    service     = "orders"
    managed-by  = "terraform"
    cost-centre = "cost-centre-canary-4471"
  }
}

resource "azurerm_resource_group" "this" {
  name     = "rg-orders-prod-uks"
  location = var.location

  tags = local.tags
}

resource "azurerm_virtual_network" "this" {
  name                = "vnet-orders-prod-uks"
  resource_group_name = azurerm_resource_group.this.name
  location            = azurerm_resource_group.this.location
  address_space       = ["10.40.0.0/16"]

  tags = local.tags
}

resource "azurerm_subnet" "aks" {
  name                 = "snet-aks"
  resource_group_name  = azurerm_resource_group.this.name
  virtual_network_name = azurerm_virtual_network.this.name
  address_prefixes     = ["10.40.0.0/20"]
}

resource "azurerm_subnet" "postgres" {
  name                 = "snet-postgres"
  resource_group_name  = azurerm_resource_group.this.name
  virtual_network_name = azurerm_virtual_network.this.name
  address_prefixes     = ["10.40.16.0/24"]

  delegation {
    name = "postgres"

    service_delegation {
      name    = "Microsoft.DBforPostgreSQL/flexibleServers"
      actions = ["Microsoft.Network/virtualNetworks/subnets/join/action"]
    }
  }
}

resource "azurerm_private_dns_zone" "postgres" {
  name                = "orders.private.postgres.database.azure.com"
  resource_group_name = azurerm_resource_group.this.name

  tags = local.tags
}

resource "azurerm_private_dns_zone_virtual_network_link" "postgres" {
  name                = "postgres"
  private_dns_zone_id = azurerm_private_dns_zone.postgres.id
  virtual_network_id  = azurerm_virtual_network.this.id

  tags = local.tags
}

resource "azurerm_key_vault" "this" {
  name                          = "kv-orders-prod-uks"
  resource_group_name           = azurerm_resource_group.this.name
  location                      = azurerm_resource_group.this.location
  tenant_id                     = var.tenant_id
  sku_name                      = "premium"
  rbac_authorization_enabled    = true
  purge_protection_enabled      = true
  soft_delete_retention_days    = 90
  public_network_access_enabled = true

  network_acls {
    default_action = "Deny"
    bypass         = "AzureServices"
  }

  tags = local.tags
}

resource "azurerm_role_assignment" "secret_officer" {
  scope                = azurerm_key_vault.this.id
  role_definition_name = "Key Vault Administrator"
  principal_id         = var.secret_officer_object_id
}

# Created with a placeholder; the real value is set outside Terraform.
resource "azurerm_key_vault_secret" "payment_api_key" {
  name         = "payment-provider-api-key"
  key_vault_id = azurerm_key_vault.this.id
  value        = "replace-me-canary-Zx81Qv"
  content_type = "text/plain"

  tags = local.tags

  lifecycle {
    ignore_changes = [value]
  }

  depends_on = [azurerm_role_assignment.secret_officer]
}

resource "azurerm_key_vault_key" "data" {
  name         = "orders-data"
  key_vault_id = azurerm_key_vault.this.id
  key_type     = "RSA"
  key_size     = 3072
  key_opts     = ["wrapKey", "unwrapKey"]

  rotation_policy {
    automatic {
      time_before_expiry = "P30D"
    }

    expire_after         = "P1Y"
    notify_before_expiry = "P45D"
  }

  depends_on = [azurerm_role_assignment.secret_officer]
}

module "postgres" {
  source = "../../modules/azure-postgres"

  name                = "psql-orders-prod-uks"
  resource_group_name = azurerm_resource_group.this.name
  location            = azurerm_resource_group.this.location
  delegated_subnet_id = azurerm_subnet.postgres.id
  private_dns_zone_id = azurerm_private_dns_zone.postgres.id
  sku_name            = "GP_Standard_D4ds_v5"
  storage_mb          = 262144
  tags                = local.tags

  depends_on = [azurerm_private_dns_zone_virtual_network_link.postgres]
}

module "storage" {
  source = "../../modules/azure-storage"

  name                = "storderspromduks"
  resource_group_name = azurerm_resource_group.this.name
  location            = azurerm_resource_group.this.location
  tags                = local.tags
}

module "aks" {
  source = "../../modules/azure-aks"

  name                = "aks-orders-prod-uks"
  resource_group_name = azurerm_resource_group.this.name
  location            = azurerm_resource_group.this.location
  node_subnet_id      = azurerm_subnet.aks.id
  tenant_id           = var.tenant_id
  tags                = local.tags
}
