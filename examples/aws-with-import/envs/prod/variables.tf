variable "region" {
  description = "Region the environment runs in."
  type        = string
  default     = "eu-west-2"
}

variable "vpc_id" {
  description = "VPC of the environment, managed by the platform team."
  type        = string
}

variable "private_subnet_ids" {
  description = "Private subnets of that VPC."
  type        = list(string)
}

variable "vpc_cidr_block" {
  description = "CIDR block of that VPC."
  type        = string
}

variable "service_security_group_ids" {
  description = "Security groups of the service's tasks."
  type        = list(string)
}

variable "image" {
  description = "Container image the service runs."
  type        = string
}

variable "dr_region" {
  description = "Region of the disaster-recovery copies."
  type        = string
  default     = "eu-west-1"
}

variable "dr_kms_key_arn" {
  description = "KMS key in the disaster-recovery region that encrypts the replica."
  type        = string
}
