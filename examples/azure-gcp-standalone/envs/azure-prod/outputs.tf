output "postgres_fqdn" {
  description = "Private name of the orders database server."
  value       = module.postgres.fqdn
}

output "aks_name" {
  description = "Name of the AKS cluster."
  value       = module.aks.name
}
