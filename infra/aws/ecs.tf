resource "aws_ecs_cluster" "main" {
  name = local.name

  setting {
    name  = "containerInsights"
    value = "disabled"
  }
}

data "aws_iam_policy_document" "ecs_tasks_assume" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["ecs-tasks.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [local.account_id]
    }
  }
}

resource "aws_iam_role" "execution" {
  name               = "${local.name}-execution"
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_assume.json
}

resource "aws_iam_role_policy_attachment" "execution" {
  role       = aws_iam_role.execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

data "aws_iam_policy_document" "execution" {
  statement {
    sid     = "ReadSecrets"
    actions = ["secretsmanager:GetSecretValue"]
    resources = [
      aws_secretsmanager_secret.generated.arn,
      aws_secretsmanager_secret.external.arn,
      aws_db_instance.main.master_user_secret[0].secret_arn,
    ]
  }
}

resource "aws_iam_role_policy" "execution" {
  name   = "secrets"
  role   = aws_iam_role.execution.id
  policy = data.aws_iam_policy_document.execution.json
}

resource "aws_iam_role" "task" {
  name               = "${local.name}-task"
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_assume.json
}

data "aws_iam_policy_document" "task" {
  statement {
    sid       = "DriveBucket"
    actions   = ["s3:ListBucket"]
    resources = [aws_s3_bucket.drive.arn]
  }

  statement {
    sid       = "DriveObjects"
    actions   = ["s3:GetObject", "s3:PutObject", "s3:DeleteObject", "s3:AbortMultipartUpload"]
    resources = ["${aws_s3_bucket.drive.arn}/*"]
  }

  statement {
    sid = "ExecuteCommand"
    actions = [
      "ssmmessages:CreateControlChannel",
      "ssmmessages:CreateDataChannel",
      "ssmmessages:OpenControlChannel",
      "ssmmessages:OpenDataChannel",
    ]
    resources = ["*"]
  }
}

resource "aws_iam_role_policy" "task" {
  name   = "app"
  role   = aws_iam_role.task.id
  policy = data.aws_iam_policy_document.task.json
}

locals {
  generated     = aws_secretsmanager_secret.generated.arn
  external      = aws_secretsmanager_secret.external.arn
  master        = aws_db_instance.main.master_user_secret[0].secret_arn
  public_origin = "https://${var.domain}"
  image         = { for name, repo in aws_ecr_repository.images : name => "${repo.repository_url}:${local.image_tag}" }
  log_options   = { "awslogs-group" = aws_cloudwatch_log_group.app.name, "awslogs-region" = var.region, "mode" = "non-blocking", "max-buffer-size" = "4m" }
  log_for       = { for name in ["provision", "migrate", "mneme", "gateway", "cloudflared"] : name => { logDriver = "awslogs", options = merge(local.log_options, { "awslogs-stream-prefix" = name }) } }
  mneme_env_vars = {
    MNEME_IDENTITY_PUBLIC_ORIGIN    = local.public_origin
    MNEME_IDENTITY_GOOGLE_ISSUER    = "https://accounts.google.com"
    MNEME_FILES_DEFAULT_QUOTA_BYTES = tostring(var.drive_default_quota_bytes)
    MNEME_STORAGE_ENDPOINT          = "s3.${var.region}.amazonaws.com"
    MNEME_STORAGE_REGION            = var.region
    MNEME_STORAGE_USE_TLS           = "true"
    MNEME_STORAGE_VIRTUAL_HOSTED    = "true"
    MNEME_STORAGE_BUCKET            = aws_s3_bucket.drive.id
    MNEME_SUBSCRIPTIONS_PROVIDER    = "fake"
    MNEME_SUBSCRIPTIONS_RETURN_URL  = "${local.public_origin}/billing"
    MNEME_LOG_LEVEL                 = "info"
    MNEME_TELEMETRY_SERVICE_NAME    = "mneme"
    MNEME_TELEMETRY_ENVIRONMENT     = var.environment
  }
  mneme_secrets = {
    MNEME_DATABASE_URL                  = "${local.generated}:database_url::"
    MNEME_SUBSCRIPTIONS_FAKE_SECRET     = "${local.generated}:billing_fake_secret::"
    MNEME_IDENTITY_GOOGLE_CLIENT_ID     = "${local.external}:google_client_id::"
    MNEME_IDENTITY_GOOGLE_CLIENT_SECRET = "${local.external}:google_client_secret::"
    MNEME_CONCIERGE_JEV_API_KEY         = "${local.external}:jev_api_key::"
    MNEME_CONCIERGE_ANTHROPIC_API_KEY   = "${local.external}:anthropic_api_key::"
    MNEME_CONCIERGE_WEBHOOK_URL         = "${local.external}:concierge_webhook_url::"
  }
}

resource "aws_ecs_task_definition" "app" {
  family                   = local.name
  network_mode             = "bridge"
  requires_compatibilities = ["EC2"]
  execution_role_arn       = aws_iam_role.execution.arn
  task_role_arn            = aws_iam_role.task.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = local.arm ? "ARM64" : "X86_64"
  }

  container_definitions = jsonencode([
    {
      name       = "provision"
      image      = local.image["migrate"]
      essential  = false
      memory     = 128
      entryPoint = ["psql"]
      command    = ["-q", "-v", "ON_ERROR_STOP=1", "-d", "postgres", "-f", "/provision.sql"]
      environment = [
        { name = "PGHOST", value = aws_db_instance.main.address },
        { name = "PGPORT", value = tostring(aws_db_instance.main.port) },
        { name = "PGSSLMODE", value = "require" },
      ]
      secrets = [
        { name = "PGUSER", valueFrom = "${local.master}:username::" },
        { name = "PGPASSWORD", valueFrom = "${local.master}:password::" },
        { name = "MNEME_DB_PASSWORD", valueFrom = "${local.generated}:db_password::" },
      ]
      logConfiguration = local.log_for["provision"]
    },
    {
      name      = "migrate"
      image     = local.image["migrate"]
      essential = false
      memory    = 128
      dependsOn = [{ containerName = "provision", condition = "SUCCESS" }]
      secrets = [
        { name = "MNEME_MIGRATE_DATABASE_URL", valueFrom = "${local.generated}:database_url::" },
      ]
      logConfiguration = local.log_for["migrate"]
    },
    {
      name                   = "mneme"
      image                  = local.image["app"]
      essential              = true
      memory                 = 1024
      memoryReservation      = 384
      readonlyRootFilesystem = true
      stopTimeout            = 20
      dependsOn              = [{ containerName = "migrate", condition = "SUCCESS" }]
      environment            = [for name, value in local.mneme_env_vars : { name = name, value = value }]
      secrets                = [for name, from in local.mneme_secrets : { name = name, valueFrom = from }]
      linuxParameters = {
        capabilities       = { drop = ["ALL"] }
        initProcessEnabled = true
      }
      dockerSecurityOptions = ["no-new-privileges"]
      logConfiguration      = local.log_for["mneme"]
    },
    {
      name              = "gateway"
      image             = local.image["gateway"]
      essential         = true
      memory            = 256
      memoryReservation = 64
      links             = ["mneme"]
      dependsOn         = [{ containerName = "mneme", condition = "START" }]
      environment = [
        { name = "MNEME_SITE_ADDRESS", value = ":80" },
        { name = "OTEL_TRACES_EXPORTER", value = "none" },
      ]
      healthCheck = {
        command     = ["CMD-SHELL", "wget -q -O /dev/null http://mneme:8080/healthz || exit 1"]
        interval    = 15
        timeout     = 5
        retries     = 3
        startPeriod = 30
      }
      logConfiguration = local.log_for["gateway"]
    },
    {
      name                   = "cloudflared"
      image                  = "cloudflare/cloudflared:${var.cloudflared_version}"
      essential              = true
      memory                 = 128
      memoryReservation      = 48
      readonlyRootFilesystem = true
      links                  = ["gateway"]
      dependsOn              = [{ containerName = "gateway", condition = "HEALTHY" }]
      command                = ["tunnel", "--no-autoupdate", "run"]
      secrets = [
        { name = "TUNNEL_TOKEN", valueFrom = "${local.generated}:cloudflare_tunnel_token::" },
      ]
      linuxParameters  = { capabilities = { drop = ["ALL"] } }
      logConfiguration = local.log_for["cloudflared"]
    },
  ])
}

resource "aws_ecs_service" "app" {
  name                               = "mneme"
  cluster                            = aws_ecs_cluster.main.id
  task_definition                    = aws_ecs_task_definition.app.arn
  launch_type                        = "EC2"
  desired_count                      = local.deployed ? 1 : 0
  deployment_minimum_healthy_percent = 100
  deployment_maximum_percent         = 200
  enable_execute_command             = true
  wait_for_steady_state              = local.deployed

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  depends_on = [aws_instance.host, aws_iam_role_policy.execution, cloudflare_zero_trust_tunnel_cloudflared_config.app]
}
