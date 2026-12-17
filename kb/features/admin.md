---
id: admin
type: feature
title: Admin console
summary: The owner sees everything about one user and acts with a recorded reason (block, revoke, grant a plan, hide a deck, change a quota, delete the account); views and actions are journaled.
tags: [feature, admin, audit, support]
related: [visitors, adr-0034-first-party-visitor-tracking, admin-context, admin-group, adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, browser-testing-without-google, billing, assistant-chat]
sources: [internal/admin/console/usecase/service.go, internal/admin/console/usecase/actions.go, internal/admin/console/usecase/events.go, internal/admin/console/usecase/ports.go, internal/admin/journal/module.go, kit/audit/audit.go, kit/audit/actor.go, cmd/mneme/main.go, internal/mneme/adminusers.go, web/src/components/AdminUserPage.tsx, web/src/components/AdminPage.tsx]
status: active
confidence: verified
last_verified: 2026-12-17@e6eea7e
---
# Admin console

A console for the owner to see everything about one user: profile and sign-ins, sessions and agent
tokens, AI spend with model tokens per call, folders, decks and cards, reviews, files and quota,
billing, chat and reports, a merged timeline of the user's actions across groups, and the journal of
admin work. Outside visitors and their IPs: [visitors](visitors.md). Status: built 2026-12-13, checked through the real Caddyfile with test accounts; one
admin role, no scoped roles.

## Rules

- The owner runs mneme alone and must answer «what happened to this person?» without SQL.
- Every action names a reason (3–500 characters) and is journaled; deleting the account also needs
  the user id typed in.
- No escalation from the web: the role is granted only by `mneme admin grant` (`task infra:admin:grant -- <email|id>`).
- Views are journaled too: looking at someone's data is itself recorded.
- User data and audit events go with the account; the admin journal stays with the name as it was.
- Retention: `audit_events` `MNEME_AUDIT_RETENTION` (365 days), `ai_calls` `MNEME_USAGE_KEEP_CALLS`
  (90 days), `admin_views` `MNEME_JOURNAL_KEEP_VIEWS` (1 year), `admin_actions` forever.

## Flows

1. After the grant, `/api/users/me` returns `role: admin` and the account menu shows «адмінка».
2. `/admin` lists accounts with search by name, email or id, plan and state (`GET /api/admin/users?q=`).
   Caddy runs `(admin_only)`: `/auth/admin` answers 403 for non-admins; the group checks
   `X-User-Role` again.
3. `/admin/u/{id}`: the overview asks users, cards, drive, billing and assistant in parallel; a
   failing group is listed in `unavailable` and the rest renders.
4. Tabs load their own section (tokens, actions timeline with group filter and cursor, decks and
   cards read-only, files, billing, chat, journal); each load records a view.
5. An action: a pending journal entry → the group call with the admin actor in the context
   (`audit.AsAdmin`) → the entry becomes ok or failed. The group's audit event names the admin, so
   the user's timeline shows «адмін …».
6. Blocking revokes sessions and agent tokens; sign-in, `/auth/session` and `/auth/agent` refuse the
   account until it is unblocked.

## Entry points

- `internal/admin/console/usecase/service.go` (sections), `actions.go` (`Service.Act`), `events.go`
  (merged timeline), `ports.go` (`Sources`, the ports every group implements).
- `internal/mneme/admin*.go`: adapters over each group, for example `adminusers.go`.
- `internal/admin/journal/module.go`; `kit/audit/audit.go` (store), `kit/audit/actor.go` (`AsAdmin`).
- CLI in `cmd/mneme/main.go`; web `AdminPage.tsx`, `AdminUserPage.tsx`.

## Integration

- Caddy `(admin_only)` → `/auth/admin`, then the app for `/api/admin/*`.
- Actor in the context (`audit.AsAdmin`, `audit.WithActor` with `agent:<token id>` or
  `agent:assistant`) → the group's audit events; the gateway header `X-Agent-Token` lets MCP tool
  events name the token.

## Gotchas

- Parts keep the camelCase JSON of the former protojson; int64 fields are numbers now, and `num()`
  in the web accepts numbers and strings.
- Audit writes are best-effort: a failed write is logged and the action still succeeds, so the
  timeline can miss an event.
- An action whose group call crashed midway stays `pending`; check the group's state before retrying.
- Short ids in the UI are the last 8 characters: uuid v7 prefixes are time and repeat across users.
- An admin cannot block or delete their own account from the console; revoke the role by CLI first.
- Browser testing without Google: set `X-User-Role admin` in both `(signed_in)` and `(admin_only)`
  ([browser-testing-without-google](../patterns/browser-testing-without-google.md)).
