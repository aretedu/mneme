output "url" {
  value = "https://${var.domain}"
}

output "tunnel_id" {
  value = cloudflare_zero_trust_tunnel_cloudflared.app.id
}

output "registry" {
  value = local.registry
}

output "repositories" {
  value = { for name, repo in aws_ecr_repository.images : name => repo.repository_url }
}

output "platform" {
  value = local.platform
}

output "image_tag" {
  value = local.image_tag
}

output "image_tag_parameter" {
  value = aws_ssm_parameter.image_tag.name
}

output "region" {
  value = var.region
}

output "cluster" {
  value = aws_ecs_cluster.main.name
}

output "service" {
  value = aws_ecs_service.app.name
}

output "instance_id" {
  value = aws_instance.host.id
}

output "log_group" {
  value = aws_cloudwatch_log_group.app.name
}

output "external_secret" {
  description = "Fill its JSON keys with task secrets:set before the first deploy."
  value       = aws_secretsmanager_secret.external.name
}

output "drive_bucket" {
  value = aws_s3_bucket.drive.id
}

output "database_endpoint" {
  value = aws_db_instance.main.address
}
