variable "bucket_name" {
  description = "Name of the bucket."
  type        = string
}

variable "kms_key_arn" {
  description = "KMS key that encrypts the objects."
  type        = string
}

variable "noncurrent_version_expiration_days" {
  description = "Days an overwritten or deleted version is kept."
  type        = number
  default     = 90
}

variable "tags" {
  description = "Tags added to the bucket."
  type        = map(string)
  default     = {}
}
