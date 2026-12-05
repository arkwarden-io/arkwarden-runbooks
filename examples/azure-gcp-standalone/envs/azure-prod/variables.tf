variable "subscription_id" {
  description = "Subscription the environment is deployed to."
  type        = string
}

variable "location" {
  description = "Azure region."
  type        = string
  default     = "uksouth"
}

variable "tenant_id" {
  description = "Entra tenant that owns the key vault."
  type        = string
}

variable "secret_officer_object_id" {
  description = "Object ID of the group that manages secrets and keys."
  type        = string
}
