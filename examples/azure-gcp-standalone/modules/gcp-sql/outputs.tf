output "connection_name" {
  description = "Connection name for the Cloud SQL connector."
  value       = google_sql_database_instance.this.connection_name
}
