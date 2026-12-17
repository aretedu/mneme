variable "region" {
  description = "AWS region of every resource."
  type        = string
  default     = "eu-central-1"
}

variable "environment" {
  description = "Environment name, used in resource names and the log group."
  type        = string
  default     = "prod"

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{1,15}$", var.environment))
    error_message = "Use 2-16 lowercase letters, digits or dashes, starting with a letter."
  }
}

variable "domain" {
  description = "Public host name of the app; OpenTofu points it at the Cloudflare tunnel."
  type        = string
  default     = "mneme.handziur.com"
}

variable "instance_type" {
  description = "EC2 instance type of the ECS host. Graviton (t4g) and x86 types both work; images are built for the matching platform."
  type        = string
  default     = "t4g.small"
}

variable "vpc_cidr" {
  description = "CIDR block of the VPC."
  type        = string
  default     = "10.40.0.0/16"
}

variable "root_volume_size" {
  description = "Size of the host root volume in GiB (OS, Docker images, Caddy certificates)."
  type        = number
  default     = 30
}

variable "db_instance_class" {
  description = "RDS instance class."
  type        = string
  default     = "db.t4g.micro"
}

variable "db_engine_version" {
  description = "RDS PostgreSQL major version."
  type        = string
  default     = "18"
}

variable "db_allocated_storage" {
  description = "Initial RDS storage in GiB."
  type        = number
  default     = 20
}

variable "db_max_allocated_storage" {
  description = "Upper bound of RDS storage autoscaling in GiB."
  type        = number
  default     = 100
}

variable "db_backup_retention_days" {
  description = "Days of RDS automated backups (point-in-time recovery window). The AWS Free plan allows at most 1; raise it to 14 after upgrading the account plan."
  type        = number
  default     = 1
}

variable "log_retention_days" {
  description = "Retention of the CloudWatch log group with the container logs."
  type        = number
  default     = 30
}

variable "noncurrent_version_days" {
  description = "Days an overwritten or deleted file version stays in the drive bucket before it is erased."
  type        = number
  default     = 7
}

variable "drive_default_quota_bytes" {
  description = "Library quota of an account without a paid plan."
  type        = number
  default     = 134217728
}

variable "ai_total_daily_micros" {
  description = "Model cost all people together may spend per UTC day, in micro-dollars."
  type        = number
  default     = 5000000
}

variable "cloudflare_zone" {
  description = "Cloudflare zone that holds the domain; the API token in CLOUDFLARE_API_TOKEN needs Tunnel edit on its account, Zone read and DNS edit on the zone."
  type        = string
  default     = "handziur.com"
}

variable "cloudflared_version" {
  description = "Tag of the cloudflare/cloudflared image."
  type        = string
  default     = "2026.12.0"
}
