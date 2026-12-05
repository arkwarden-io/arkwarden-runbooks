variable "name" {
  description = "Name of the service and prefix of its resources."
  type        = string
}

variable "vpc_id" {
  description = "VPC the service runs in."
  type        = string
}

variable "public_subnet_ids" {
  description = "Subnets the load balancer is placed in."
  type        = list(string)
}

variable "private_subnet_ids" {
  description = "Subnets the tasks run in."
  type        = list(string)
}

variable "certificate_arn" {
  description = "ACM certificate the HTTPS listener serves."
  type        = string
}

variable "image" {
  description = "Container image, with tag or digest."
  type        = string
}

variable "container_port" {
  description = "Port the container listens on."
  type        = number
  default     = 8080
}

variable "cpu" {
  description = "Task CPU units."
  type        = number
}

variable "memory" {
  description = "Task memory in MiB."
  type        = number
}

variable "desired_count" {
  description = "Initial number of tasks."
  type        = number
}

variable "min_count" {
  description = "Fewest tasks autoscaling keeps."
  type        = number
}

variable "max_count" {
  description = "Most tasks autoscaling starts."
  type        = number
}

variable "secret_arns" {
  description = "Secrets the tasks may read."
  type        = list(string)
  default     = []
}

variable "log_retention_in_days" {
  description = "Days the container logs are kept."
  type        = number
  default     = 30
}

variable "tags" {
  description = "Tags added to every resource."
  type        = map(string)
  default     = {}
}
