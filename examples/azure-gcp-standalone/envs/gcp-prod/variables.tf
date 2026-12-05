variable "project_id" {
  description = "Project the environment is deployed to."
  type        = string
}

variable "region" {
  description = "Region of the regional resources."
  type        = string
  default     = "europe-west2"
}

variable "network_id" {
  description = "VPC network the database gets its private address on."
  type        = string
}

variable "image" {
  description = "Container image of the orders API, with tag or digest."
  type        = string
}
