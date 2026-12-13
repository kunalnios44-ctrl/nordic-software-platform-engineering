module "network" {
  source = "../../modules/network"

  name      = "nordic-platform-development"
  vpc_cidr  = var.vpc_cidr
  tags      = var.tags

  private_subnets = {
    development_a = {
      cidr              = "10.20.1.0/24"
      availability_zone = "${var.aws_region}a"
    }
    development_b = {
      cidr              = "10.20.2.0/24"
      availability_zone = "${var.aws_region}b"
    }
  }
}
