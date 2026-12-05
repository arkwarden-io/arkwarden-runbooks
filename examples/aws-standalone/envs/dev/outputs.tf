output "load_balancer_dns_name" {
  description = "Point the service's DNS record here."
  value       = module.service.load_balancer_dns_name
}

output "database_endpoint" {
  description = "Endpoint of the ledger database."
  value       = module.database.endpoint
}
