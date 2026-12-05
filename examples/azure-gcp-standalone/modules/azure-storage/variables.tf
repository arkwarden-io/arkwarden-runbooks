variable "name" {
  description = "Name of the storage account (3 to 24 lowercase letters and digits)."
  type        = string
}

variable "resource_group_name" {
  description = "Resource group of the account."
  type        = string
}

variable "location" {
  description = "Azure region."
  type        = string
}

variable "tags" {
  description = "Tags added to the account."
  type        = map(string)
  default     = {}
}
