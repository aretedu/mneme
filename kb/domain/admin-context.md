---
id: admin-context
type: architecture
title: Admin bounded context
summary: DDD canvas of admin (supporting): a downstream console over every group's admin port; own aggregates are the journal Action (reason, outcome) and View; role checked twice.
tags: [architecture, ddd, admin, aggregates]
related: [visitors, adr-0034-first-party-visitor-tracking, context-map, glossary, admin-group, adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit]
sources: [internal/admin/visits/domain/visits.go, internal/admin/journal/domain/journal.go, internal/admin/README.md, internal/mneme/adminusers.go, internal/mneme/admincards.go, kit/auth]
status: active
confidence: verified
last_verified: 2026-12-17@e6eea7e
---
# Admin bounded context

Purpose: let an admin see everything about one user and act with a recorded reason. Subdomain:
moderation (supporting). Code `internal/admin`, schema `admin`. Module wiring:
[admin-group](../modules/admin-group.md). Feature: [admin](../features/admin.md).

Most of what the console shows belongs to other contexts: admin is downstream of every group
and conforms to the port each group offers (`internal/mneme/admin*.go`). Its own model is small.

## Aggregates

| aggregate | root and parts | invariants | refers by id to |
|---|---|---|---|
| Action | `journal.Action` | reason of 3 to 500 characters; written as `pending` before the action runs, then `ok` or `failed` with the error; keeps a snapshot of the target's name | admin, target user |
| View | `journal.View` | one row each time an admin opens a section of a user's data | admin, target user |
| Visitor | `visits.Visitor` with its `visits.View` rows | id is random and lives in a cookie; `user_id` once set is never cleared; bot once flagged stays flagged; gone after 90 days or with the account | user (optional) |

## Policies

- The role is checked twice: the gateway asks `/auth/admin`, the handler checks `X-User-Role`
  again with `kit/auth.RequireAdmin`.
- The journal is the admins' record, not the user's: it outlives account deletion. The user's own
  trail is the `audit_events` of each group, deleted with the account ([ADR-0028](../decisions/ADR-0028-audit-events-in-kit.md)).

## Communication

- In: REST `/api/admin/*`; the public beacon `POST /api/visits` behind `(visitor)`.
- Out: the admin port of every group, including `delete_account`, which starts the normal
  account deletion flow.
