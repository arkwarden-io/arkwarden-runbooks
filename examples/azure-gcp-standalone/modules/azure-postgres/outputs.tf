output "fqdn" {
  description = "Fully qualified name of the server."
  value       = azurerm_postgresql_flexible_server.this.fqdn
}

output "id" {
  description = "Resource ID of the server."
  value       = azurerm_postgresql_flexible_server.this.id
}
