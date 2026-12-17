---
id: account-deletion-flow
type: architecture
title: Account deletion across groups
summary: DELETE /api/users/me runs in-process hooks: billing, cards, assistant, drive, admin visits, sessions, agent tokens, users audit, then the user row; idempotent, a failure leaves the account for retry.
tags: [architecture, users, deletion]
related: [adr-0034-first-party-visitor-tracking, adr-0031-modular-monolith, adr-0028-audit-events-in-kit, adr-0027-admin-console-and-role, adr-0025-shelve-audio-service, adr-0026-shelve-poetry-and-clean-audio-traces, invariants, users-group, new-group-checklist]
sources: [internal/users/users.go::New, internal/mneme/bridges.go::userData, internal/billing/billing.go, internal/cards/cards.go, internal/assistant/assistant.go, internal/drive/drive.go, kb/features/auth.md]
status: active
confidence: verified
last_verified: 2026-12-17@e6eea7e
---
# Account deletion across groups

Entry: `DELETE /api/users/me` → accounts usecase runs the `OnDelete` hooks registered in
`internal/users/users.go::New`, then deletes the user row. All hooks run in the same process
([ADR-0031](../decisions/ADR-0031-modular-monolith.md)).

Order (as registered):

1. `others.DeleteUserData`, which is `internal/mneme/bridges.go::userData`, calling each group's
   `DeleteUserData` in turn:
   1. billing — subscription, saved method, checkouts, payments, its `audit_events`; first, so no
      renewal is charged later.
   2. cards — decks with the usual cascade, its `audit_events`.
   3. assistant — conversations, messages, classifications, reports, pending actions, `ai_calls`,
      `ai_usage`, its `audit_events`; the anonymous daily `ai_totals` stay.
   4. drive — files and objects, its `audit_events`. Runs after the groups that reference files, so
      they never point at a deleted file.
   5. admin — the user's visitors and page views (`internal/admin/admin.go::Group.DeleteUserData`);
      the admin journal stays.
2. identity `Forget` — sessions.
3. agents `Forget` — OAuth clients' tokens, pending codes, personal tokens.
4. users `audit_events`.
5. the user row. Audio and poetry hooks were removed on 2026-12-12 ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md), [ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).

Until 2026-12-13 the billing and drive gRPC hooks did not erase their audit events; the group
`DeleteUserData` methods do. An admin can start the same flow with the `delete_account` action
(confirm = user id); the admin journal keeps the action with the target's name.

Properties:
- Hooks run one by one; a failing hook aborts with the account still present while earlier hooks
  have already deleted their data. Every hook is idempotent, so the user just retries.
- There are no per-call timeouts any more; the request context bounds the whole chain.
- A new group that stores user data adds `DeleteUserData` and joins `userData` before drive. See
  [new-group-checklist](../patterns/new-group-checklist.md).
- The web app removed the delete-account button on 2026-11-29; the endpoint stays.
