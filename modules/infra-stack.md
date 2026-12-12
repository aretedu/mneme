---
id: infra-stack
type: module
title: infra (local stack, gateway, CI templates)
summary: Compose stack: Postgres per service, migrate job per module, Caddy gateway (forward_auth, CSP), RustFS, Victoria stack, Grafana, seeds, reusable CI workflows and rulesets.
tags: [module, infra, compose, caddy, ci]
related: [adr-0025-shelve-audio-service, adr-0026-shelve-poetry-and-clean-audio-traces, adr-0002-gateway-forward-auth, adr-0004-database-per-service, adr-0009-victoria-stack-otlp-direct, new-service-checklist, observability-gotchas]
sources: [infra/README.md, infra/compose.yaml, infra/gateway/Caddyfile, infra/postgres/init/01-services.sql, infra/Taskfile.yaml, infra/.github/workflows, infra/github/rulesets]
status: active
confidence: verified
last_verified: 2026-12-12@e70723f
---
# infra (local stack, gateway, CI templates)

Responsibility: running everything locally and the CI building blocks. Services, ports and tasks:
`infra/README.md`.

## Invariants
- Gateway is the only published entry (`127.0.0.1:80`); services publish no ports.
- `postgres-provision` creates missing databases and roles on every start, so a new service works on
  an old volume; `postgres/init` runs only on an empty volume.
- One `migrate/migrate` job per module, each with its own migrations table.
- Services: users, cards, drive, assistant, billing; audio and poetry were removed on 2026-12-12 ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md), [ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).
- No mock OIDC since 2026-12-12: users signs in with the real Google client from `.env`; compose fails
  fast without `MNEME_GOOGLE_CLIENT_ID`/`_SECRET`. UI checks without Google use the temporary-gateway pattern.
- `.env` is git-ignored; `.env.example` documents it. Never commit `.env`.
- Seeds: `task seed` (demo registry author "mneme", user 01900000-0000-7000-8000-00000000d3e0) and
  `task seed:test USER_ID=<uuid>` (decks from `cards/test/*.json`, idempotent by name).

## CI (not active yet)
Reusable `go.yml`, `proto.yml`, `web.yml` and `actions/go-setup` pinned to the moving tag `ci-v1`;
rulesets as code in `github/`. Templates assume published kit/contracts and a `GO_PRIVATE_TOKEN` org
secret; callers (`ci.yml` per repo) are not written. Committed 2026-11-13 (df3ea97, b0e79c1), not pushed.

## Status
Uncommitted on 2026-11-30: CSP for Google Fonts in the Caddyfile and an owner's commented line in
`compose.yaml` (not to be committed with other hunks).
