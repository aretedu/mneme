---
id: admin-group
type: module
title: admin group
summary: Admin console backend: /api/admin/* REST over Go ports that every group implements in internal/mneme, actions with a required reason, and its own journal of admin actions and views.
tags: [module, admin, audit]
related: [visitors, adr-0034-first-party-visitor-tracking, adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, users-group, web-app, invariants]
sources: [internal/admin/visits/module.go, internal/admin/console/usecase/ports.go, internal/mneme/adminusers.go, internal/admin/README.md, internal/admin/console/usecase/service.go, internal/admin/console/usecase/actions.go, internal/admin/console/usecase/events.go, internal/admin/journal, internal/admin/admin.go]
status: active
confidence: verified
last_verified: 2026-12-17@e6eea7e
---
# admin group

Responsibility: let an admin see and act on one user across all groups, and see who visits the
site. Modules `console` (aggregation, actions, REST), `journal` and `visits` (schema `admin`). Routes, actions, config:
`internal/admin/README.md`. Web pages: `web/src/components/AdminPage.tsx`, `AdminUserPage.tsx`.

## Depends on / used by
- Gateway routes `/api/admin/*` here only after `(admin_only)` (`/auth/admin`).
- Reads and acts through `console/usecase.Sources`: `Users`, `Cards`, `Drive`, `Billing`, `Assistant`
  and one `Events` per group, implemented by `internal/mneme/admin*.go` over the groups' services.
- `visits` takes `Names` (accounts `BatchGet`) and the public origin; the admin group's
  `DeleteUserData` is the last step of the account deletion chain.
- Nothing calls it except the gateway; `/api/visits` is its only route open to guests (`(visitor)`).

## Invariants
- Every route is behind `kit/auth.RequireAdmin` (`rest_test.go`).
- A group whose call fails with anything but not found, invalid or conflict is listed in
  `unavailable`; the rest of the page still renders (`usecase/service_test.go`).
- Every call runs with `audit.AsAdmin(ctx, adminID)`, so group events name the admin.
- An action needs a 3–500 rune reason; `delete_account` needs `confirm` equal to the user id; an
  admin cannot block or delete themselves (`usecase/actions_test.go`).
- The journal entry is written before the upstream call and finished after it, so a crash leaves
  `pending`, never a silent action. The journal is not deleted with the account.

## Decisions (cheap to reverse)
- Responses are Go structs in `console/usecase/types.go` whose JSON matches the former protojson
  (camelCase, null times, empty lists); int64 now comes as numbers and `num()` in the web accepts both.
- Views are kept `KEEP_VIEWS` (1 year); actions forever; visitors and page views `VISITS_KEEP` (90 days).
- The beacon rate limit is in memory per process (`visits/adapter/in/rest/limiter.go`).

## Status
Built 2026-12-13 as a service, folded into the monolith the same day. Open: Grafana dashboard.
