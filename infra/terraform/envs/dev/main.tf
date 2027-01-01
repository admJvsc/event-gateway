locals {
  name_prefix = "${var.project_name}-${var.env}"
  common_tags = {
    Project     = var.project_name
    Environment = var.env
    ManagedBy   = "terraform"
  }
}

module "vpc" {
  source             = "../../modules/vpc"
  name_prefix        = local.name_prefix
  enable_nat_gateway = var.enable_nat_gateway
  tags               = local.common_tags
}

module "ecr" {
  source      = "../../modules/ecr"
  name_prefix = local.name_prefix
  tags        = local.common_tags
}

module "sqs" {
  source      = "../../modules/sqs"
  name_prefix = local.name_prefix
  tags        = local.common_tags
}

module "storages" {
  source      = "../../modules/storages"
  name_prefix = local.name_prefix
  tags        = local.common_tags
}

module "ecs_service" {
  source              = "../../modules/ecs-service"
  name_prefix         = local.name_prefix
  aws_region          = var.aws_region
  vpc_id              = module.vpc.vpc_id
  public_subnet_ids   = module.vpc.public_subnet_ids
  private_subnet_ids  = module.vpc.private_subnet_ids
  container_image     = "${module.ecr.repository_url}:${var.image_tag}"
  desired_count       = var.desired_count
  sqs_queue_url       = module.sqs.queue_url
  sqs_queue_arn       = module.sqs.queue_arn
  dynamodb_table_name = module.storages.table_name
  dynamodb_table_arn  = module.storages.table_arn
  tags                = local.common_tags
}