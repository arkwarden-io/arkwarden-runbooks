variable "name" {
  description = "Name of the cluster."
  type        = string
}

variable "resource_group_name" {
  description = "Resource group of the cluster."
  type        = string
}

variable "location" {
  description = "Azure region."
  type        = string
}

variable "node_subnet_id" {
  description = "Subnet the nodes join."
  type        = string
}

variable "tenant_id" {
  description = "Entra tenant that authenticates cluster users."
  type        = string
}

variable "tags" {
  description = "Tags added to the cluster."
  type        = map(string)
  default     = {}
}
