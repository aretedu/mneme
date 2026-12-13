---
id: admin-service
type: module
title: admin service
summary: Admin console backend: /api/admin/* REST aggregating every service's AdminService over gRPC, actions with a required reason, and its own journal of admin actions and views.
tags: [module, admin, audit, grpc]
related: [adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, users-service, web-app, invariants]
sources: [admin/README.md, admin/internal/console/usecase/service.go, admin/internal/console/usecase/actions.go, admin/internal/console/usecase/events.go, admin/internal/journal, admin/internal/app/app.go]
status: active
confidence: verified
last_verified: 2026-12-13@0000000
---
# admin service

Responsibility: let an admin see and act on one user across all services. Modules `console`
(aggregation, actions, REST) and `journal` (database `admin`). Routes, actions, config:
`admin/README.md`. Web pages: `web/src/components/AdminPage.tsx`, `AdminUserPage.tsx`.

## Depends on / used by
- Gateway routes `/api/admin/*` here only after `(admin_only)` (`/auth/admin`).
- Calls `AdminService` of users, cards, drive, billing, assistant and their `audit.v1` `ListEvents`.
- Serves no gRPC; nothing calls it except the gateway.

## Invariants
- Every route is behind `kit/auth.RequireAdmin` (`rest_test.go`).
- A service that does not answer (unavailable, deadline, unimplemented, internal) is listed in
  `unavailable`; the rest of the page still renders (`usecase/service_test.go`).
- Every outgoing call carries `x-audit-actor: admin:<id>`, so service events name the admin.
- An action needs a 3–500 rune reason; `delete_account` needs `confirm` equal to the user id; an
  admin cannot block or delete themselves (`usecase/actions_test.go`).
- The journal entry is written before the upstream call and finished after it, so a crash leaves
  `pending`, never a silent action. The journal is not deleted with the account.

## Decisions (cheap to reverse)
- Upstream protos pass through as protojson (int64 as strings); the web converts with `num()`.
- Views are kept `KEEP_VIEWS` (1 year); actions forever.

## Status
Built 2026-12-13, not committed at writing time. Open: GitHub repo, Grafana dashboard, gRPC
caller authentication.
