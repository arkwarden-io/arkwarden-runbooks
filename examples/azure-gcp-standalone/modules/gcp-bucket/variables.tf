variable "name" {
  description = "Name of the bucket."
  type        = string
}

variable "location" {
  description = "Location of the bucket."
  type        = string
}

variable "kms_key_id" {
  description = "Customer-managed key that encrypts the objects."
  type        = string
}

variable "labels" {
  description = "Labels added to the bucket."
  type        = map(string)
  default     = {}
}
