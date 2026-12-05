output "arn" {
  description = "ARN of the instance, for replicas in other regions."
  value       = aws_db_instance.this.arn
}

output "endpoint" {
  description = "Connection endpoint, host and port."
  value       = aws_db_instance.this.endpoint
}
