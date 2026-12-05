variable "domain_name" {
  description = "Name the certificate is issued for."
  type        = string
}

variable "zone_name" {
  description = "Public Route 53 zone that holds the validation records."
  type        = string
}

variable "tags" {
  description = "Tags added to the certificate."
  type        = map(string)
  default     = {}
}
