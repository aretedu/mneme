---
id: system-overview
type: architecture
title: mneme system overview
summary: Eleven repos, one Caddy gateway, seven Go services with a database each, gRPC between them, React UI; where each piece lives and how a request flows.
tags: [architecture, overview, polyrepo]
related: [adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, adr-0025-shelve-audio-service, adr-0026-shelve-poetry-and-clean-audio-traces, invariants, adr-0001-polyrepo-with-go-work, adr-0002-gateway-forward-auth, adr-0003-grpc-between-services, adr-0004-database-per-service]
sources: [infra/README.md, infra/gateway/Caddyfile, infra/compose.yaml, go.work, docs/README.md]
status: active
confidence: verified
last_verified: 2026-12-12@e70723f
---
# mneme system overview

mneme is a learning platform: flash cards with spaced repetition and AI agents that edit decks. GitHub org `aretedu`, Go module paths `github.com/aretedu/mneme-<repo>`.
UI language is Ukrainian; code, commits and docs are English.

## Repos (all siblings under `~/dev/prj/mneme`, which is not a repo)

| repo | kind | what |
|---|---|---|
| `kit` | Go library | infrastructure only: service bootstrap, http, grpc, postgres, telemetry, images, safe fetch, S3 |
| `contracts` | proto + generated Go | every gRPC API between services (buf v2, `gen/go` committed) |
| `users` | service | accounts, Google sign-in + sessions, agent access (OAuth 2.1 server, personal tokens) |
| `cards` | service | decks, folders, cards, plugins, review, registry, transfer (JSON import/export, deck document) |
| `drive` | service | files and quotas; the only S3 client |
| `audio` | service, shelved | CPU speech synthesis and audio lessons; out of the stack since 2026-12-12 ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md)) |
| `poetry` | service, shelved | poems and their learning; out of the stack since 2026-12-12 ([ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)) |
| `billing` | service | plans, subscriptions, test payments (fake provider), renewals, entitlements |
| `assistant` | service | MCP server, public SKILL.md, assistant chat (triage, deck work, reports) |
| `admin` | service | admin console backend `/api/admin/*`: aggregates every service's `AdminService`, journal of admin actions |
| `ai` | Go library | model clients behind interfaces: Jev, Claude, Gemini, test fakes |
| `web` | React + Vite | the whole UI, built into the gateway image |
| `infra` | compose | Postgres, Caddy gateway, RustFS, Victoria stack, Grafana, seed, CI templates |
| `docs` | markdown | feature docs `docs/features/<feature>/` (10 files each) |
| `kb` | markdown | this knowledge base |

`go.work` in the workspace root (outside every repo) points the services at local `kit`,
`contracts`, `drive` and `ai` until they are published; see [ADR-0001](../decisions/ADR-0001-polyrepo-with-go-work.md).

## Request flow

1. Browser → Caddy on `http://localhost` (one origin for UI and API, no CORS).
2. `/api/*` routes go through `forward_auth` to `users:8080/auth/session`: the cookie is checked,
   writes from a foreign `Origin` get 403, and the user id and role come back as `X-User-ID` and
   `X-User-Role`. Client-sent `X-User-ID`, `X-User-Role`, `X-Agent-Scope`, `X-Agent-Token` are stripped first.
   `/api/admin/*` asks `users:8080/auth/admin` instead (403 unless the role is `admin`).
3. Caddy proxies to the service by prefix: `/api/users` users, `/api/{cards,decks,review,registry,folders,plugins}` cards,
   `/api/drive` drive, `/api/billing` billing (its `/webhooks/*` public), `/api/assistant` assistant,
   `/api/admin` admin.
4. `/mcp` goes through `forward_auth` to `users:8080/auth/agent` (bearer token) and then to assistant.
5. Services trust `X-User-ID` (kit `auth` middleware) and publish no ports in compose.
6. Every other path is the SPA: hashed `/assets/*` cached for a year, everything else `index.html` with a strict CSP.

## Service-to-service (gRPC, port 9090)

- users → billing, cards, assistant, drive: `UserDataService/DeleteUserData` on account deletion.
- drive, assistant → billing: `EntitlementService/GetEntitlements` for plan limits.
- cards → drive: `FileService` (upload stream, download, copy, delete).
- drive → cards: `FileOwnerService/ReleaseFiles` before a library delete.
- cards → users: `UserService/BatchGetUsers` for author names in the registry.
- assistant → cards: `AgentService` for MCP tools and the chat (refuses writes to AI-locked decks).
- admin → users, cards, drive, billing, assistant: `AdminService` and `audit.v1.AuditService/ListEvents`,
  with `x-audit-actor: admin:<id>` metadata ([ADR-0027](../decisions/ADR-0027-admin-console-and-role.md)).
- Services never call each other over HTTP.

## Data

One Postgres, one database and role per service (`cards`, `users`, `drive`, `assistant`, `billing`, `admin`),
and inside a service one migrations table per module (`<module>_schema_migrations`), one compose
migrate job per module. Every service database except `admin` also holds `audit_events` from
`kit/audit/migrations` ([ADR-0028](../decisions/ADR-0028-audit-events-in-kit.md)). No foreign keys across modules. Files live in RustFS bucket `mneme-drive`.

## Observability

Services push traces, metrics and logs over OTLP/HTTP straight to VictoriaTraces, VictoriaMetrics and
VictoriaLogs (no collector); Caddy exports gateway spans. Grafana has dashboards for cards and users
only (`infra/observability/grafana/dashboards/`).

## Status (2026-11-30)

- Nothing is published: no GitHub repos pushed, no tags, CI callers not written (templates exist in infra).
- No production deployment; local stack only. See [pending-platform-work](../gotchas/pending-platform-work.md).
