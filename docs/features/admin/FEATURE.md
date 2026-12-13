# Admin

A console for the owner to see everything about one user and act on it: profile and sign-ins,
sessions and agent tokens, AI spend with model tokens per call, folders, decks and cards, reviews,
files and quota, billing, chat and reports, a merged timeline of the user's actions across all
services, and a journal of what admins did. Actions (block, revoke, grant a plan, hide or delete a
deck, change a quota, delete a file, reset the AI budget, delete the account) need a reason.

## Scope

- the `admin` role in users, granted only by CLI; blocking accounts
- `AdminService` in users, cards, drive, billing and assistant
- audit events in every service database (`kit/audit`), the `ai_calls` table in assistant
- the `admin` service (`/api/admin/*`) with its journal
- pages `/admin` and `/admin/u/{id}[/{tab}]`, the «адмінка» link in the account menu

Not here: how each service works ([billing](../billing/FEATURE.md),
[assistant-chat](../assistant-chat/FEATURE.md) and the rest).

## Status

Built 2026-12-13; checked through the real Caddyfile with test accounts. One admin role, no
scoped roles; gRPC callers are not authenticated inside the compose network.

## Read next

[business-context](business-context.md) →
[end-to-end-flow](end-to-end-flow.md) →
[per-app-responsibility](per-app-responsibility.md) →
[backend-structure](backend-structure.md) →
[frontend-structure](frontend-structure.md) →
[data-model](data-model.md) →
[integration-points](integration-points.md) →
[known-gotchas](known-gotchas.md) →
[entry-points.json](entry-points.json)
