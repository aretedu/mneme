---
id: invariants
type: architecture
title: Cross-service invariants
summary: Rules every change must keep across repos: trust boundary, ownership, module isolation, deletion cascades, quotas, hostile input, no code comments.
tags: [architecture, invariants, security]
related: [adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, system-overview, adr-0002-gateway-forward-auth, adr-0005-modules-never-import-each-other, account-deletion-flow, hostile-input]
sources: [infra/gateway/Caddyfile, kit/auth, users/internal/app/app.go, drive/internal/files/adapter/out/postgres/queries/files.sql, cards/internal/app/bridge.go]
status: active
confidence: verified
last_verified: 2026-11-30@967e78e
---
# Cross-service invariants

Each line is a rule, where it is enforced, and how to check it.

## Trust boundary

1. Only the gateway sets `X-User-ID` and `X-User-Role`; Caddy strips any client-sent `X-User-ID`,
   `X-User-Role`, `X-Agent-Scope`, `X-Agent-Token` before routing (`infra/gateway/Caddyfile`,
   `request_header -X-User-ID`). Checked on 2026-12-13: forged headers without a cookie get 401.
   Services must never publish ports outside the compose network.
2. Services never see cookies or bearer tokens; users validates them in `/auth/session` and `/auth/agent`.
2a. `/api/admin/*` passes `(admin_only)` (`/auth/admin`, 403 for non-admins) and the admin service
   checks `X-User-Role` again (`kit/auth.RequireAdmin`). The role is set only by the users CLI;
   blocked accounts are refused by `/auth/session`, `/auth/agent` and the Google callback.
3. Writes from a foreign `Origin` are refused by `/auth/session` (403). `MNEME_IDENTITY_PUBLIC_ORIGIN`
   is the only allowed origin.

## Ownership

4. Every row belongs to a user; another user's data answers "not found", never 403
   (cards README "auth"). Shared and public decks are read only through `registry` routes.
5. A drive file belongs to one owner and one service; library ids in import open only the caller's files.

## Module isolation

6. Modules never import each other, inside one service either. Connections are consumer-side ports
   implemented in `internal/app` (for example `cards/internal/app/bridge.go::reviewCards`) and
   delete hooks registered there. Pure shared packages are allowed: `cards/internal/content`
   (document model), `poetry/internal/verse` (text normalization) and `assistant/internal/deckops`
   (deck operations for MCP tools and the chat). On 2026-11-30 the only other
   cross-module import is in tests (`cards/internal/cards/*plugins_test.go` → `plugins`).
   Check: [ports-and-hooks](../patterns/ports-and-hooks.md).
7. No foreign keys between modules; each module has its own migrations table.

## Deletion

8. Deleting a deck deletes its cards, their review states, review log and review settings
   (hooks in `cards/internal/app/app.go`). Deleting an account runs hooks in a fixed order; see
   [account-deletion-flow](account-deletion-flow.md).
8a. Each `DeleteUserData` also erases the user's `audit_events`; the assistant deletes `ai_calls`.
   The admin journal (database `admin`) keeps its entries with a name snapshot.
9. Drive asks the owning service to release a file (`FileOwnerService/ReleaseFiles`) before deleting
   it, so no service keeps a reference to a missing file.

## Quotas and limits

10. Quota is reserved in the same transaction as the file row by a conditional `UPDATE`
    (`drive/.../queries/files.sql`, `used_bytes + size <= COALESCE(quota_bytes, plan_quota)`), so
    concurrent uploads never exceed it. The plan quota comes from billing `EntitlementService`;
    when billing is down drive and assistant use their free defaults instead of failing. The AI
    budget is model cost per person and UTC day, checked before a request and charged after
    every model call ([ADR-0023](../decisions/ADR-0023-ai-budget-in-model-cost.md)). Full library → gRPC `RESOURCE_EXHAUSTED` → HTTP 507.
11. Every user input has a size limit checked before parsing; see [hostile-input](../patterns/hostile-input.md).

## Concurrency

12. Whole-document edits carry a version: deck document `ETag`/`If-Match` (412), poems `version` (409),
    poetry answers name their stage (409). Last-write-wins exists only for concurrent review answers
    on one card (known gap).

## Code conventions

13. No comments in any hand-written file (Go, proto, SQL, TS, CSS, YAML); generated code exempt.
    See [code-conventions](../patterns/code-conventions.md).
