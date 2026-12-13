variable "aws_region" {
  description = "AWS region for the production environment."
  type        = string
  default     = "eu-north-1"
}

variable "vpc_cidr" {
  description = "Production VPC IPv4 CIDR block."
  type        = string
  default     = "10.30.0.0/16"
}

variable "tags" {
  description = "Common resource tags for the production environment."
  type        = map(string)
  default = {
    Project     = "nordic-software-platform-engineering"
    Environment = "production"
    ManagedBy   = "terraform"
  }
}
