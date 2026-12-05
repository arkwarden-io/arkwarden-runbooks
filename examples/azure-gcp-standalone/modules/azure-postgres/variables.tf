variable "name" {
  description = "Name of the server."
  type        = string
}

variable "resource_group_name" {
  description = "Resource group of the server."
  type        = string
}

variable "location" {
  description = "Azure region."
  type        = string
}

variable "delegated_subnet_id" {
  description = "Subnet delegated to PostgreSQL flexible servers."
  type        = string
}

variable "private_dns_zone_id" {
  description = "Private DNS zone for the server."
  type        = string
}

variable "sku_name" {
  description = "Compute SKU."
  type        = string
}

variable "storage_mb" {
  description = "Storage in MiB."
  type        = number
}

variable "tags" {
  description = "Tags added to the server."
  type        = map(string)
  default     = {}
}
