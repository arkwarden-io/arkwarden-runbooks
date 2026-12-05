variable "name" {
  description = "Identifier of the instance and prefix of its groups."
  type        = string
}

variable "vpc_id" {
  description = "VPC the database runs in."
  type        = string
}

variable "subnet_ids" {
  description = "Private subnets the instance may use."
  type        = list(string)
}

variable "allowed_cidr_blocks" {
  description = "Networks whose clients may connect."
  type        = list(string)
}

variable "engine_version" {
  description = "PostgreSQL version."
  type        = string
  default     = "17.5"
}

variable "instance_class" {
  description = "Instance class."
  type        = string
}

variable "allocated_storage" {
  description = "Initial storage in GiB."
  type        = number
}

variable "multi_az" {
  description = "Run a standby in a second zone."
  type        = bool
  default     = false
}

variable "backup_retention_period" {
  description = "Days automated backups are kept."
  type        = number
}

variable "kms_key_arn" {
  description = "KMS key that encrypts the storage."
  type        = string
}

variable "tags" {
  description = "Tags added to every resource."
  type        = map(string)
  default     = {}
}
