variable "region" {
  description = "Region the environment runs in."
  type        = string
  default     = "eu-west-1"
}

variable "zone_name" {
  description = "Public Route 53 zone of the environment's domain."
  type        = string
  default     = "dev.ledger.example.com"
}

variable "image" {
  description = "Container image the service runs."
  type        = string
  default     = "123456789012.dkr.ecr.eu-west-1.amazonaws.com/ledger-api:1.14.2"
}
