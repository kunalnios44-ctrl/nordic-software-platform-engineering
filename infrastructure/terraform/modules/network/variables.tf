variable "name" {
  description = "Name prefix applied to the VPC and subnet resources."
  type        = string

  validation {
    condition     = length(trimspace(var.name)) > 0
    error_message = "name must not be empty."
  }
}

variable "vpc_cidr" {
  description = "IPv4 CIDR block for the VPC."
  type        = string

  validation {
    condition     = can(cidrnetmask(var.vpc_cidr))
    error_message = "vpc_cidr must be a valid IPv4 CIDR block."
  }
}

variable "private_subnets" {
  description = "Private subnet definitions keyed by a stable subnet name."
  type = map(object({
    cidr              = string
    availability_zone = string
  }))

  validation {
    condition = length(var.private_subnets) > 0 && alltrue([
      for subnet in values(var.private_subnets) :
      can(cidrnetmask(subnet.cidr)) && length(trimspace(subnet.availability_zone)) > 0
    ])
    error_message = "Define at least one private subnet; each subnet must have a valid IPv4 CIDR block and a non-empty availability zone."
  }
}

variable "tags" {
  description = "Tags applied to all resources created by this module."
  type        = map(string)
  default     = {}
}
