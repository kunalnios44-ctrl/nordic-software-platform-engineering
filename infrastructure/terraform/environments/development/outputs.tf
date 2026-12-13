output "vpc_id" {
  description = "Development VPC ID."
  value       = module.network.vpc_id
}

output "private_subnet_ids" {
  description = "Development private subnet IDs."
  value       = module.network.private_subnet_ids
}
