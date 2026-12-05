locals {
  name = "ledger-prod"

  tags = {
    Environment = "prod"
    Service     = "ledger"
    ManagedBy   = "terraform"
    CostCentre  = "cost-centre-canary-4471"
  }
}

module "network" {
  source = "../../modules/network"

  name       = local.name
  cidr_block = "10.30.0.0/16"
  azs        = ["eu-west-2a", "eu-west-2b", "eu-west-2c"]
}

module "kms" {
  source = "../../modules/kms"

  alias                   = local.name
  description             = "Encrypts the ledger ${local.name} database, bucket and secrets"
  deletion_window_in_days = 30
}

module "storage" {
  source = "../../modules/storage"

  bucket_name = "acme-${local.name}-exports"
  kms_key_arn = module.kms.key_arn
}

module "database" {
  source = "../../modules/database"

  name                    = local.name
  vpc_id                  = module.network.vpc_id
  subnet_ids              = module.network.private_subnet_ids
  allowed_cidr_blocks     = [module.network.vpc_cidr_block]
  instance_class          = "db.r7g.large"
  allocated_storage       = 100
  multi_az                = true
  backup_retention_period = 35
  kms_key_arn             = module.kms.key_arn
}

module "api_key" {
  source = "../../modules/secret"

  name                    = "${local.name}/payment-provider-api-key"
  description             = "API key for the payment provider"
  kms_key_arn             = module.kms.key_arn
  recovery_window_in_days = 30
}

module "certificate" {
  source = "../../modules/certificate"

  domain_name = "api.ledger.example.com"
  zone_name   = var.zone_name
}

module "service" {
  source = "../../modules/service"

  name               = local.name
  vpc_id             = module.network.vpc_id
  public_subnet_ids  = module.network.public_subnet_ids
  private_subnet_ids = module.network.private_subnet_ids
  certificate_arn    = module.certificate.arn
  image              = var.image
  cpu                = 1024
  memory             = 2048
  desired_count      = 3
  min_count          = 3
  max_count          = 12
  secret_arns        = [module.api_key.arn, module.database.master_user_secret_arn]
}
