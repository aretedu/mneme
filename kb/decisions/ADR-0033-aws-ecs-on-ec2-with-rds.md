---
id: adr-0033-aws-ecs-on-ec2-with-rds
type: adr
title: Production on AWS ECS on EC2 with RDS, written for OpenTofu
summary: One ECS-on-EC2 task (provision, migrate, mneme, Caddy, cloudflared) behind a Cloudflare tunnel with no inbound ports, RDS Postgres 18, S3 via task role, Secrets Manager; OpenTofu.
tags: [decision, infra, aws, deploy]
related: [adr-0002-gateway-forward-auth, adr-0008-s3-via-aws-sdk, adr-0032-one-database-schema-per-group, adr-0009-victoria-stack-otlp-direct, infra-stack, pending-platform-work, public-origin-must-match]
sources: [infra/aws/README.md, infra/aws/tunnel.tf, infra/aws/ecs.tf, infra/aws/database.tf, infra/aws/versions.tf, infra/postgres/Dockerfile, infra/postgres/provision.sql, kit/objectstore/objectstore.go::Config.credentials]
status: active
confidence: verified
last_verified: 2026-12-15@adcbd3a
decision: accepted
---
# ADR-0033: Production on AWS ECS on EC2 with RDS, written for OpenTofu

Date: 2026-12-15 · Decision: accepted · Deciders: owner

## Context
Nothing was deployed. The owner chose AWS, the database in RDS, DNS for `handziur.com` at Cloudflare
(proxied), CloudWatch logs instead of the Victoria stack, S3 access through an IAM role
instead of keys, and OpenTofu instead of Terraform.

## Decision
- `infra/aws`: one ECS cluster on one EC2 instance (`t4g.small`) in a public subnet, no inbound
  security group rules; one service with one bridge-mode task: `provision` and `migrate` (one-shot,
  image `infra/postgres/Dockerfile`) before `mneme`, then `gateway` (Caddy on `:80`, no published
  ports) and `cloudflared`. No ALB and no API Gateway: Caddy keeps `forward_auth`, the MCP `401`
  with `WWW-Authenticate`, the SPA and long requests.
- Ingress through a Cloudflare tunnel managed by OpenTofu (`infra/aws/tunnel.tf`): tunnel, ingress
  rule to `http://gateway:80`, proxied CNAME; TLS ends at Cloudflare. Caddy trusts private ranges
  (only `cloudflared` reaches it) and reads the client IP from `CF-Connecting-IP`.
- RDS PostgreSQL 18 in private subnets; the master password is managed by RDS; `provision.sql`
  runs as the master and needs `GRANT mneme TO CURRENT_USER` because the master is not a superuser.
- `kit/objectstore` uses the default AWS credential chain when no keys are set (ECS task role).
- Secrets in Secrets Manager: `generated` by OpenTofu, `external` filled by the owner.
- State in S3 with `use_lockfile`, encrypted by OpenTofu with KMS key `alias/mneme-tofu-state`.
- Telemetry endpoints stay empty in production; container stdout goes to CloudWatch.

## Consequences
- A release is `task infra:aws:push` (images tagged with the commit sha, the tag written to SSM
  `/mneme/<env>/image-tag`) and then `tofu apply`, which reads the tag; the deploy is rolling, the
  old task stops after the new one is healthy. OpenTofu needs `CLOUDFLARE_API_TOKEN`.
- `bootstrap` (state bucket and KMS key) writes the gitignored `backend.tfbackend` for `tofu init`.
- The stack no longer runs with Terraform because of the `encryption` block.
- The database password lives in the encrypted state and in Secrets Manager.
- The fake billing provider is live: plan upgrades cost nothing and raise AI budgets.

## Alternatives considered
- One EC2 with compose and Postgres on EBS — rejected by the owner: the database belongs in RDS.
- ECS Fargate with an ALB — more per month (ALB, NAT or public IPs per task) for one task.
- Open ports 80/443 limited to Cloudflare's ranges with Let's Encrypt — replaced by the tunnel:
  no inbound rules, no certificates, no IP list to keep current.
- API Gateway instead of Caddy — needs a Lambda authorizer, cannot shape the MCP `401`, 30 s
  integration timeout, VPC link, and the SPA would move to CloudFront.

## Revisit when
More than one instance is needed, or a real payment provider and
Victoria in production are added.
