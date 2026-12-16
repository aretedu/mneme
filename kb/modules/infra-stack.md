---
id: infra-stack
type: module
title: infra (local stack, gateway, CI templates)
summary: Compose stack: one Postgres database with a schema per group, one migrate job, the mneme app, Caddy gateway (forward_auth, CSP), RustFS, Victoria stack, Grafana, seeds, rulesets.
tags: [module, infra, compose, caddy, ci]
related: [adr-0033-aws-ecs-on-ec2-with-rds, adr-0025-shelve-audio-service, adr-0026-shelve-poetry-and-clean-audio-traces, adr-0002-gateway-forward-auth, adr-0032-one-database-schema-per-group, adr-0009-victoria-stack-otlp-direct, new-group-checklist, observability-gotchas]
sources: [infra/README.md, infra/compose.yaml, infra/gateway/Caddyfile, infra/postgres/provision.sql, infra/Taskfile.yaml, .github/workflows/ci.yaml, infra/github/rulesets]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# infra (local stack, gateway)

Responsibility: running everything locally. Services, ports and tasks:
`infra/README.md`.

## Invariants
- Gateway is the only published entry for the app (`127.0.0.1:80`); `mneme` publishes no port.
  Postgres (5432) and RustFS (9000, console 9001) are published on loopback for `task run`.
- `postgres-provision` creates the `mneme` role, database and group schemas if missing on every
  start (`postgres/provision.sql`), so it works on old volumes too.
- One `migrate` job runs `postgres/migrate.sh`: every module into its group schema with its own
  `<module>_schema_migrations` table ([ADR-0032](../decisions/ADR-0032-one-database-schema-per-group.md)).
- Old volumes from before 2026-12-13 still hold the per-service databases (`users`, `cards`, …);
  their data was copied into the schemas and they are no longer read.
- App: one `mneme` service built from the root `Dockerfile`; audio and poetry were removed on 2026-12-12 ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md), [ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).
- No mock OIDC since 2026-12-12: users signs in with the real Google client from `.env`; compose fails
  fast without `MNEME_GOOGLE_CLIENT_ID`/`_SECRET`. UI checks without Google use the temporary-gateway pattern.
- `.env` is git-ignored; `.env.example` documents it. Never commit `.env`.
- Seeds: `task seed` (demo registry author "mneme", user 01900000-0000-7000-8000-00000000d3e0) and
  `task seed:test USER_ID=<uuid>` (decks from `test/decks/*.json`, idempotent by name).

## Production
AWS stack in `infra/aws` (OpenTofu, ECS on EC2, RDS), see [ADR-0033](../decisions/ADR-0033-aws-ecs-on-ec2-with-rds.md)
and `infra/aws/README.md`. It reuses `postgres/provision.sql` (password from `MNEME_DB_PASSWORD`)
and the Caddyfile (site address from `MNEME_SITE_ADDRESS`, `:80` locally).

## CI (not active yet)
One workflow at the repo root, `.github/workflows/ci.yaml` (lint, test, integration, image, web, infra),
since 2026-12-13; rulesets as code in `infra/github/` for the one repo `aretedu/mneme`. Not pushed, so never run.

