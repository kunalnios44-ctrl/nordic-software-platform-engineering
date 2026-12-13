variable "aws_region" {
  description = "AWS region for the development environment."
  type        = string
  default     = "eu-north-1"
}

variable "vpc_cidr" {
  description = "Development VPC IPv4 CIDR block."
  type        = string
  default     = "10.20.0.0/16"
}

variable "tags" {
  description = "Common resource tags for the development environment."
  type        = map(string)
  default = {
    Project     = "nordic-software-platform-engineering"
    Environment = "development"
    ManagedBy   = "terraform"
  }
}
