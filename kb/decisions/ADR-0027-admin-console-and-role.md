---
id: adr-0027-admin-console-and-role
type: adr
title: Admin console as its own service, admin role in users set only by CLI
summary: A new admin service aggregates per-service AdminService gRPC APIs behind /api/admin/*; the admin role lives in users, is granted only by CLI and travels as X-User-Role from the gateway.
tags: [decision, admin, users, security, gateway]
related: [adr-0028-audit-events-in-kit, adr-0002-gateway-forward-auth, adr-0004-database-per-service, admin-service, users-service, invariants]
sources: [admin/README.md, admin/internal/console/usecase/service.go, admin/internal/console/usecase/actions.go, users/cmd/users/main.go, infra/gateway/Caddyfile, kit/auth, contracts/proto/mneme/users/v1/admin.proto]
status: active
confidence: verified
last_verified: 2026-12-13@0000000
decision: accepted
---
# ADR-0027: Admin console as its own service, admin role in users set only by CLI

Date: 2026-12-13 · Decision: accepted · Deciders: project owner

## Context
The owner needs to see everything about a user (profile, sign-ins, sessions, agent tokens, AI
spend and model tokens, decks and cards, files, billing, chat, actions) and act on it (block,
revoke, grant a plan, moderate the registry, delete). There was no role: the assistant had an env
list of developer ids for reports. Each service owns its database ([ADR-0004](ADR-0004-database-per-service.md)).

## Decision
- `users.role` (`user` | `admin`), `blocked_at`, `blocked_reason`. The role is changed only by
  `mneme-users admin grant|revoke <email|id>` (`task admin:grant -- <email>` in infra), never by HTTP.
- `/auth/session` returns `X-User-Role`; Caddy copies it and strips a client-sent one. The
  `(admin_only)` snippet asks `/auth/admin` (403 for non-admins) before `/api/admin/*`, and
  `kit/auth.RequireAdmin` checks the header again in the admin service. The assistant uses the same
  role for reports; `MNEME_CONCIERGE_DEVELOPER_IDS` is gone.
- Every service serves `mneme.<svc>.v1.AdminService` (reads and actions) on its gRPC port. The new
  `admin` service is a REST aggregator: it calls them in parallel with a timeout each, passes the
  protos through as protojson parts and lists services that did not answer in `unavailable`
  instead of failing the page.
- The admin service has its own database with a journal of admin actions (reason required,
  pending → ok/failed, target name snapshot) and of section views. The journal survives account
  deletion: it records what admins did, not user data.
- Blocking refuses session, agent and Google sign-in and revokes sessions and agent tokens at once.

## Consequences
- A new service that stores user data adds read methods to its `AdminService` and a section to the
  console, besides its `UserDataService`.
- Granting a role needs shell access to the users container; there is no UI to escalate.
- gRPC callers are still unauthenticated inside the compose network, as for `DeleteUserData`.

## Alternatives considered
- Admin routes inside each service: no single page, the role check repeated everywhere.
- Reading other databases from the admin service: breaks ADR-0004 and couples schemas.
- Env list of admin ids: needs a restart and cannot be audited.

## Revisit when
More than one admin works on the system (roles with scopes), or gRPC gets caller authentication.
