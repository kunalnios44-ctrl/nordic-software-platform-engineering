module "network" {
  source = "../../modules/network"

  name     = "nordic-platform-production"
  vpc_cidr = var.vpc_cidr
  tags     = var.tags

  private_subnets = {
    production_a = {
      cidr              = "10.30.1.0/24"
      availability_zone = "${var.aws_region}a"
    }
    production_b = {
      cidr              = "10.30.2.0/24"
      availability_zone = "${var.aws_region}b"
    }
  }
}
