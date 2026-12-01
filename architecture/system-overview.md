---
id: system-overview
type: architecture
title: mneme system overview
summary: Ten repos, one Caddy gateway, eight Go services with a database each, gRPC between them, React UI; where each piece lives and how a request flows.
tags: [architecture, overview, polyrepo]
related: [invariants, adr-0001-polyrepo-with-go-work, adr-0002-gateway-forward-auth, adr-0003-grpc-between-services, adr-0004-database-per-service]
sources: [infra/README.md, infra/gateway/Caddyfile, infra/compose.yaml, go.work, docs/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@967e78e
---
# mneme system overview

mneme is a learning platform: flash cards with spaced repetition, audio lessons, learning poems by
heart, AI agents that edit decks. GitHub org `aretedu`, Go module paths `github.com/aretedu/mneme-<repo>`.
UI language is Ukrainian; code, commits and docs are English.

## Repos (all siblings under `~/dev/prj/mneme`, which is not a repo)

| repo | kind | what |
|---|---|---|
| `kit` | Go library | infrastructure only: service bootstrap, http, grpc, postgres, telemetry, images, safe fetch, S3 |
| `contracts` | proto + generated Go | every gRPC API between services (buf v2, `gen/go` committed) |
| `users` | service | accounts, Google sign-in + sessions, agent access (OAuth 2.1 server, personal tokens) |
| `cards` | service | decks, folders, cards, plugins, review, registry, transfer (JSON import/export, deck document) |
| `drive` | service | files and quotas; the only S3 client |
| `audio` | service | CPU speech synthesis, characters, audio lesson jobs |
| `poetry` | service | poems, stress dictionary, staged learning, drawings, recordings (hidden in UI since 2026-11-29) |
| `billing` | service | plans, subscriptions, test payments (fake provider), renewals, entitlements |
| `assistant` | service | MCP server, public SKILL.md, Gemini assistant of the JSON editor, assistant chat (triage, deck work, reports) |
| `ai` | Go library | model clients behind interfaces: Jev, Claude, Gemini, test fakes |
| `web` | React + Vite | the whole UI, built into the gateway image |
| `infra` | compose | Postgres, Caddy gateway, mock OIDC, RustFS, Victoria stack, Grafana, seed, CI templates |
| `docs` | markdown | feature docs `docs/features/<feature>/` (10 files each) |
| `kb` | markdown | this knowledge base |

`go.work` in the workspace root (outside every repo) points the services at local `kit`,
`contracts`, `drive` and `ai` until they are published; see [ADR-0001](../decisions/ADR-0001-polyrepo-with-go-work.md).

## Request flow

1. Browser → Caddy on `http://localhost` (one origin for UI and API, no CORS).
2. `/api/*` routes go through `forward_auth` to `users:8080/auth/session`: the cookie is checked,
   writes from a foreign `Origin` get 403, and the user id comes back as `X-User-ID`.
   Client-sent `X-User-ID`, `X-Agent-Scope`, `X-Agent-Token` are stripped first.
3. Caddy proxies to the service by prefix: `/api/users` users, `/api/{cards,decks,review,registry,folders,plugins}` cards,
   `/api/drive` drive, `/api/billing` billing (its `/webhooks/*` public), `/api/audio` audio, `/api/poetry` poetry, `/api/assistant` assistant.
4. `/mcp` goes through `forward_auth` to `users:8080/auth/agent` (bearer token) and then to assistant.
5. Services trust `X-User-ID` (kit `auth` middleware) and publish no ports in compose.
6. Every other path is the SPA: hashed `/assets/*` cached for a year, everything else `index.html` with a strict CSP.

## Service-to-service (gRPC, port 9090)

- users → billing, cards, audio, poetry, assistant, drive: `UserDataService/DeleteUserData` on account deletion.
- drive, assistant → billing: `EntitlementService/GetEntitlements` for plan limits.
- cards, audio, poetry → drive: `FileService` (upload stream, download, copy, delete).
- drive → cards, audio, poetry: `FileOwnerService/ReleaseFiles` before a library delete.
- cards → users: `UserService/BatchGetUsers` for author names in the registry.
- audio → cards: `DeckContentService` for the spoken text of a deck.
- assistant → cards: `AgentService` for MCP tools and the chat (refuses writes to AI-locked decks).
- The web app calls audio directly for poem speech; services never call each other over HTTP.

## Data

One Postgres, one database and role per service (`cards`, `users`, `drive`, `audio`, `poetry`, `assistant`, `billing`),
and inside a service one migrations table per module (`<module>_schema_migrations`), one compose
migrate job per module. No foreign keys across modules. Files live in RustFS bucket `mneme-drive`.

## Observability

Services push traces, metrics and logs over OTLP/HTTP straight to VictoriaTraces, VictoriaMetrics and
VictoriaLogs (no collector); Caddy exports gateway spans. Grafana has dashboards for cards and users
only (`infra/observability/grafana/dashboards/`).

## Status (2026-11-30)

- Nothing is published: no GitHub repos pushed, no tags, CI callers not written (templates exist in infra).
- No production deployment; local stack only. See [pending-platform-work](../gotchas/pending-platform-work.md).
