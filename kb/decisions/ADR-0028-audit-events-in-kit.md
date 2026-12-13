---
id: adr-0028-audit-events-in-kit
type: adr
title: Audit events in each service database through kit/audit
summary: One shared audit_events table in every service database, written best-effort after a successful action with the actor from context; the admin console merges them; deleted with the account.
tags: [decision, audit, kit, admin, privacy]
related: [adr-0027-admin-console-and-role, kit-library, admin-group, account-deletion-flow]
sources: [kit/audit/audit.go, kit/audit/actor.go, kit/audit/migrations, internal/mneme/adminevents.go, internal/admin/console/usecase/events.go, infra/compose.yaml]
status: active
confidence: verified
last_verified: 2026-12-13@0000000
decision: accepted
---
# ADR-0028: Audit events in each service database through kit/audit

Date: 2026-12-13 · Decision: accepted · Deciders: project owner

## Context
The admin console must show what a user (or an agent or admin acting for them) did. Logs in
VictoriaLogs expire and are not per user; a central event service would be a new write path on
every request.

## Decision
- `kit/audit` holds the event model (user, time, service, kind, actor `user|agent|admin|system`,
  subject, data ≤4 KiB), a pgx store, a janitor and `auditgrpc` serving `ListEvents`.
- The table comes from `kit/audit/migrations`, applied to each service database by its own
  migrate job with `x-migrations-table=audit_schema_migrations` (one schema, no copies).
- Services record after the action succeeded; a failure is logged and never fails the action.
- The actor comes from context: gRPC metadata `x-audit-actor` (`admin:<id>` from the console,
  `agent:<token id>` from MCP calls, `agent:assistant` from the chat), otherwise the user.
- Retention: `MNEME_AUDIT_RETENTION` (365 days). Each `DeleteUserData` erases the user's events.
- The console merges `ListEvents` from all services by `(at desc, id desc)` with a cursor.

## Consequences
- A new user-facing action should record an event; nothing enforces it.
- Reviews are read from `review_log`, not duplicated as events.

## Alternatives considered
- Central audit service: one more hop on every write and a single point of failure.
- Logs only: no per-user query, retention follows log storage.

## Revisit when
Events are needed for compliance (then writes must not be best-effort) or volume makes per-service
tables slow.
