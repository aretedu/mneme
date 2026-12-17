---
id: system-overview
type: architecture
title: mneme system overview
summary: One repo and one Go binary (modular monolith) with six groups, one Postgres database with a schema per group, one Caddy gateway, React UI; where each piece lives and how a request flows.
tags: [architecture, overview, monolith]
related: [adr-0030-monorepo-with-preserved-history, adr-0031-modular-monolith, adr-0032-one-database-schema-per-group, adr-0002-gateway-forward-auth, adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, adr-0029-ai-clients-in-kit, invariants, account-deletion-flow]
sources: [cmd/mneme/main.go, internal/mneme/mneme.go, infra/compose.yaml, infra/gateway/Caddyfile, infra/postgres/provision.sql, go.mod, README.md]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# mneme system overview

mneme is a learning platform: flash cards with spaced repetition and AI agents that edit decks.
GitHub org `aretedu`, repo and Go module `github.com/aretedu/mneme`. UI language is Ukrainian;
code, commits and docs are English.

## Layout (one repo at `~/dev/prj/mneme`, [ADR-0030](../decisions/ADR-0030-monorepo-with-preserved-history.md))

| path | what |
|---|---|
| `cmd/mneme` | the only binary: server, plus `mneme admin grant\|revoke` |
| `internal/mneme` | composition root: config, schema pools, group wiring, cross-group adapters, root router |
| `internal/users` | accounts, Google sign-in + sessions, forward-auth endpoints, agent access (OAuth 2.1, personal tokens) |
| `internal/cards` | plugins, decks + folders, cards, review, registry, transfer (JSON import/export, deck document) |
| `internal/drive` | files and quotas, the only S3 client; `internal/drive/client` is the in-process file API |
| `internal/billing` | plans, subscriptions, test payments (fake provider), renewals, entitlements |
| `internal/assistant` | MCP server, public SKILL.md, assistant chat (Claude-led deck work and reports, Jev gates), AI usage |
| `internal/admin` | admin console `/api/admin/*` over Go ports of every group, journal of admin actions |
| `kit` | infrastructure only: bootstrap, http, auth headers, postgres, telemetry, images, safe fetch, S3, audit, AI clients |
| `web` | the React app, built into the gateway image |
| `infra` | compose stack, Caddy gateway, Postgres provisioning and migrate script, observability, seed |
| `test/decks` | sample decks loaded by `task infra:seed:test` |
| `attic/audio`, `attic/poetry` | shelved services with their own `go.mod`, not built ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md), [ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)) |
| `kb` | this knowledge base: features, domain model, decisions, patterns, gotchas |

Each group is `internal/<group>/<group>.go` (`Config`, `New`, `Handler`, `Workers`, `DeleteUserData`)
over modules laid out as in [hexagonal-module-layout](../patterns/hexagonal-module-layout.md).

## Request flow

1. Browser → Caddy on `http://localhost` (one origin for UI and API, no CORS).
2. `/api/*` goes through `forward_auth` to `mneme:8080/auth/session`: the cookie is checked,
   writes from a foreign `Origin` get 403, and the user id and role come back as `X-User-ID` and
   `X-User-Role`. Client-sent `X-User-ID`, `X-User-Role`, `X-Agent-Scope`, `X-Agent-Token` are stripped first.
   `/api/admin/*` asks `/auth/admin` instead (403 unless the role is `admin`); `/mcp` asks
   `/auth/agent` (bearer token). `/api/billing/webhooks/*`, `/auth/*`, `/oauth/*`, `/.well-known/*`
   and `/skill/*` are public.
3. Caddy proxies to `mneme:8080`; the root mux picks the group by prefix (`internal/mneme/mneme.go::Routes`),
   the group checks `X-User-ID` with `SignedIn`. The app publishes no port in compose.
4. Every other path is the SPA: hashed `/assets/*` cached for a year, everything else `index.html` with a strict CSP.

## Between groups (in process, [ADR-0031](../decisions/ADR-0031-modular-monolith.md))

| caller → callee | port | adapter in `internal/mneme` |
|---|---|---|
| users → billing, cards, assistant, drive | account deletion hook | `userData` |
| drive, assistant → billing | plan limits | `storagePlans`, `aiBudget` |
| cards → drive | `internal/drive/client` | `drive.Group.Client` |
| drive → cards | release files before a library delete | `fileOwners` |
| cards registry → users | author names | `authors` |
| assistant → cards | deck operations, refuses writes to AI-locked decks | `agentDecks` |
| admin → every group | console ports, audit lists | `admin*.go` |

## Data ([ADR-0032](../decisions/ADR-0032-one-database-schema-per-group.md))

One Postgres database `mneme`, role `mneme`, one schema per group; each group gets a pool with
`search_path=<group>`. One migrations table per module, applied by the `migrate` compose job
(`infra/postgres/migrate.sh`). Every group schema except `admin` holds `audit_events`
([ADR-0028](../decisions/ADR-0028-audit-events-in-kit.md)). No foreign keys across modules.
Files live in RustFS bucket `mneme-drive`.

## Observability

The binary pushes traces, metrics and logs over OTLP/HTTP straight to VictoriaTraces,
VictoriaMetrics and VictoriaLogs as service `mneme`; database spans and pool metrics carry
`mneme.module=<group>`. Caddy exports gateway spans. Grafana dashboards: cards and users views
filtered by route and module (`infra/observability/grafana/dashboards/`).

## Status (2026-12-13)

- Not pushed; old GitHub repos must be deleted before the first push. No production deployment.
  See [pending-platform-work](../gotchas/pending-platform-work.md).
