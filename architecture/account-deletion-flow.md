---
id: account-deletion-flow
type: architecture
title: Account deletion across services
summary: DELETE /api/users/me runs delete hooks in order billing, cards, assistant, drive, sessions, agent tokens, then the user row; hooks are idempotent, a failure leaves the account for retry.
tags: [architecture, users, deletion, grpc]
related: [adr-0028-audit-events-in-kit, adr-0027-admin-console-and-role, adr-0025-shelve-audio-service, adr-0026-shelve-poetry-and-clean-audio-traces, invariants, users-service, new-service-checklist]
sources: [users/internal/app/app.go, users/README.md, docs/features/auth/known-gotchas.md, cards/internal/app/userdata.go, assistant/internal/app/userdata.go]
status: active
confidence: verified
last_verified: 2026-12-12@1a50f48
---
# Account deletion across services

Entry: `DELETE /api/users/me` in users → accounts usecase runs `OnDelete` hooks registered in
`users/internal/app/app.go` (lines with `accountsModule.OnDelete`), then deletes the user row.

Order (as registered):

0. billing `mneme.billing.v1.UserDataService/DeleteUserData` — subscription, saved method,
   checkouts, payments (since 2026-12-02); first, so no renewal is charged later.
1. cards `mneme.cards.v1.UserDataService/DeleteUserData` — decks with the usual cascade.
2. assistant `mneme.assistant.v1.UserDataService/DeleteUserData` — chat conversations, messages,
   classifications, reports, pending actions (since 2026-12-01).
3. drive `mneme.drive.v1.UserDataService/DeleteUserData` — files and objects. Runs after the
   services that reference files, so they never point at a deleted file.
4. identity `Forget` — sessions.
5. agents `Forget` — OAuth clients' tokens, pending codes, personal tokens.
6. the user row. The audio and poetry hooks were removed on 2026-12-12 ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md), [ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).

Each service hook also erases that service's `audit_events` rows; the assistant hook deletes
`ai_calls` and `ai_usage` too. An admin can start the same flow with the `delete_account` action
(confirm = user id); the admin journal keeps the action with the target's name. Verified on
2026-12-13 with a test account: zero audit rows left in all five databases.

Properties:

- Hooks run one by one; a failing hook aborts with the account still present while earlier hooks
  have already deleted their data. Every hook is idempotent, so the user just retries.
- Each gRPC call has its own timeout (`MNEME_<SERVICE>_TIMEOUT`, default 10s).
- A new service that stores user data must add a `UserDataService` in contracts, implement it, and
  register a hook here before the drive hook. See [new-service-checklist](../patterns/new-service-checklist.md).
- The web app removed the delete-account button on 2026-11-29; the endpoint stays.
