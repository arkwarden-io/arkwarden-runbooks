output "sql_connection_name" {
  description = "Connection name of the orders database, for the Cloud SQL connector."
  value       = module.sql.connection_name
}

output "api_url" {
  description = "URL of the orders API."
  value       = module.api.url
}
