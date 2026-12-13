output "vpc_id" {
  description = "Production VPC ID."
  value       = module.network.vpc_id
}

output "private_subnet_ids" {
  description = "Production private subnet IDs."
  value       = module.network.private_subnet_ids
}
