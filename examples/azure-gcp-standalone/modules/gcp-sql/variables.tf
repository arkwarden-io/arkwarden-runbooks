variable "name" {
  description = "Name of the instance."
  type        = string
}

variable "region" {
  description = "Region of the instance."
  type        = string
}

variable "network_id" {
  description = "VPC network the instance gets its private address on."
  type        = string
}

variable "kms_key_id" {
  description = "Customer-managed key that encrypts the disks."
  type        = string
}

variable "tier" {
  description = "Machine tier."
  type        = string
}

variable "user_labels" {
  description = "Labels added to the instance."
  type        = map(string)
  default     = {}
}
