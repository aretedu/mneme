resource "aws_db_subnet_group" "main" {
  name       = local.name
  subnet_ids = aws_subnet.private[*].id
}

resource "aws_db_parameter_group" "main" {
  name_prefix = "${local.name}-pg${var.db_engine_version}-"
  family      = "postgres${var.db_engine_version}"

  parameter {
    name  = "rds.force_ssl"
    value = "1"
  }

  parameter {
    name  = "log_min_duration_statement"
    value = "1000"
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_db_instance" "main" {
  identifier     = local.name
  engine         = "postgres"
  engine_version = var.db_engine_version
  instance_class = var.db_instance_class

  allocated_storage     = var.db_allocated_storage
  max_allocated_storage = var.db_max_allocated_storage
  storage_type          = "gp3"
  storage_encrypted     = true

  username                    = "mneme_admin"
  manage_master_user_password = true

  db_subnet_group_name   = aws_db_subnet_group.main.name
  vpc_security_group_ids = [aws_security_group.db.id]
  parameter_group_name   = aws_db_parameter_group.main.name
  publicly_accessible    = false
  multi_az               = false

  backup_retention_period    = var.db_backup_retention_days
  backup_window              = "01:00-01:30"
  maintenance_window         = "sun:02:00-sun:03:00"
  auto_minor_version_upgrade = true
  copy_tags_to_snapshot      = true
  deletion_protection        = true
  skip_final_snapshot        = false
  final_snapshot_identifier  = "${local.name}-final"

  enabled_cloudwatch_logs_exports = ["postgresql"]

  lifecycle {
    prevent_destroy = true
  }
}

resource "random_password" "db" {
  length  = 40
  special = false
}

resource "random_password" "billing_fake" {
  length  = 48
  special = false
}

resource "aws_secretsmanager_secret" "generated" {
  name                    = "${local.name}/generated"
  description             = "Values OpenTofu generates: the mneme role password, its database URL, the fake billing secret, the Cloudflare tunnel token"
  recovery_window_in_days = 7
}

resource "aws_secretsmanager_secret_version" "generated" {
  secret_id = aws_secretsmanager_secret.generated.id
  secret_string = jsonencode({
    db_password             = random_password.db.result
    database_url            = "postgres://mneme:${random_password.db.result}@${aws_db_instance.main.address}:${aws_db_instance.main.port}/mneme?sslmode=require"
    billing_fake_secret     = random_password.billing_fake.result
    cloudflare_tunnel_token = data.cloudflare_zero_trust_tunnel_cloudflared_token.app.token
  })
}

locals {
  external_secret_keys = [
    "google_client_id",
    "google_client_secret",
    "jev_api_key",
    "anthropic_api_key",
    "concierge_webhook_url",
  ]
}

resource "aws_secretsmanager_secret" "external" {
  name                    = "${local.name}/external"
  description             = "Google OAuth client, model API keys and concierge webhook, copied from the GitHub production environment by every deploy"
  recovery_window_in_days = 7
}

resource "aws_secretsmanager_secret_version" "external" {
  secret_id     = aws_secretsmanager_secret.external.id
  secret_string = jsonencode({ for key in local.external_secret_keys : key => "" })

  lifecycle {
    ignore_changes = [secret_string]
  }
}
