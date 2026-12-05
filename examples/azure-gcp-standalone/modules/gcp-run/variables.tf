variable "name" {
  description = "Name of the service."
  type        = string
}

variable "region" {
  description = "Region of the service."
  type        = string
}

variable "image" {
  description = "Container image, with tag or digest."
  type        = string
}

variable "service_account" {
  description = "Email of the service account the containers run as."
  type        = string
}

variable "secret_id" {
  description = "Secret Manager secret exposed to the container."
  type        = string
}

variable "labels" {
  description = "Labels added to the service."
  type        = map(string)
  default     = {}
}
