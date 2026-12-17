---
id: infra-stack
type: module
title: infra (local stack, gateway, CI and deploy)
summary: Compose stack: one Postgres database with a schema per group, migrate job, the app, Caddy gateway, mock OIDC, RustFS, Victoria stack, Grafana, seeds; CI and deploy workflows, rulesets.
tags: [module, infra, compose, caddy, ci]
related: [adr-0036-ci-cd-and-local-sign-in, browser-testing-without-google, adr-0033-aws-ecs-on-ec2-with-rds, adr-0025-shelve-audio-service, adr-0026-shelve-poetry-and-clean-audio-traces, adr-0002-gateway-forward-auth, adr-0032-one-database-schema-per-group, adr-0009-victoria-stack-otlp-direct, new-group-checklist, observability-gotchas]
sources: [infra/README.md, infra/compose.yaml, infra/oidc/login.html, .github/workflows/deploy.yaml, infra/gateway/Caddyfile, infra/postgres/provision.sql, infra/Taskfile.yaml, .github/workflows/ci.yaml, infra/github/rulesets]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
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
- App: one `mneme` service built from the root `Dockerfile`; audio and poetry were removed on 2026-12-12 ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md), [ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).
- Sign-in goes to the `oidc` service (mock OIDC at `http://oidc.localhost:8090/google`, page
  `oidc/login.html`) since 2026-12-17; the stack needs no Google client
  ([browser-testing-without-google](../patterns/browser-testing-without-google.md), [ADR-0036](../decisions/ADR-0036-ci-cd-and-local-sign-in.md)).
- `.env` is git-ignored; `.env.example` documents it. Never commit `.env`.
- Seeds: `task seed` (demo registry author "mneme", user 01900000-0000-7000-8000-00000000d3e0) and
  `task seed:test USER_ID=<uuid>` (decks from `test/decks/*.json`, idempotent by name).

## Production
AWS stack in `infra/aws` (OpenTofu, ECS on EC2, RDS), see [ADR-0033](../decisions/ADR-0033-aws-ecs-on-ec2-with-rds.md)
and `infra/aws/README.md`. It reuses `postgres/provision.sql` (password from `MNEME_DB_PASSWORD`)
and the Caddyfile (site address from `MNEME_SITE_ADDRESS`, `:80` locally). A merge to `main` that
touches more than the `paths-ignore` list (docs, kb, tests, local stack) deploys it through `.github/workflows/deploy.yaml` ([ADR-0036](../decisions/ADR-0036-ci-cd-and-local-sign-in.md)).

## CI
`.github/workflows/ci.yaml` runs on pull requests to `main`; the ruleset in `infra/github/` requires
its job `required` and allows no bypass. Job list and reasons in [ADR-0036](../decisions/ADR-0036-ci-cd-and-local-sign-in.md).

