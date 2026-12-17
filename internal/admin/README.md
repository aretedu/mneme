# admin group

Admin console backend. It lets an admin see everything about one user (profile, sign-ins, agent
tokens, AI spend and token counts, events, decks and cards, files, billing, chat) and act on the
account. The group owns no user data: it reads each group through Go ports
(`console/usecase/ports.go`) that `internal/mneme/admin*.go` implement over the other groups and
their audit stores, and keeps only its own journal of what admins did and looked at.

Feature: `kb/features/admin.md` and `kb/features/visitors.md`. Modules: `console` (aggregation and
REST), `journal` (admin actions and views), `visits` (page views of every visitor, guests included). A group of the mneme monolith (`internal/admin`); the app is built and run from the
repo root ([README](../../README.md)).

## Access

- Only users with `role = 'admin'` in the users group. The role is granted from the CLI only:
  `mneme admin grant <email|id>` (`task infra:admin:grant -- <email>` from the repo root).
- The gateway sends `/api/admin/*` through `forward_auth /auth/admin`, which answers 403 to
  everyone else, and copies `X-User-ID` and `X-User-Role`. The group checks
  `X-User-Role: admin` again on every route.
- Every call runs with `audit.AsAdmin(ctx, adminID)`, so the events the call causes in other
  groups are attributed to the admin.

## HTTP

All routes need an admin. `{id}` is the user id. Read routes answer an object whose keys are
parts; each part is a Go struct from `console/usecase/types.go` with camelCase JSON (times are
RFC 3339, empty times `null`). `unavailable` lists groups whose call failed; their parts are
missing and the rest of the page still works.

| route | parts |
|---|---|
| `GET /api/admin/users?q=&limit=&offset=` | `accounts` (`accounts`, `total`), `plans` (`plans` map id → plan) |
| `GET /api/admin/users/{id}` | `account`, `library`, `storage`, `billing`, `ai` |
| `GET /api/admin/users/{id}/tokens` | `sessions`, `agentTokens` |
| `GET /api/admin/users/{id}/ai?days=&before=&limit=` | `usage`, `calls` |
| `GET /api/admin/users/{id}/library` | `summary`, `folders`, `decks` |
| `GET /api/admin/users/{id}/decks/{deck}` | `deck` (deck and cards with review state) |
| `GET /api/admin/users/{id}/reviews?before=&limit=` | `reviews` |
| `GET /api/admin/users/{id}/files?limit=&offset=` | `storage`, `files` |
| `GET /api/admin/users/{id}/billing` | `billing` |
| `GET /api/admin/users/{id}/chat?conversation=&before=&limit=` | `conversations`, `messages`, `reports` |
| `GET /api/admin/users/{id}/events?before=&beforeId=&service=&kind=&limit=` | `{"events","unavailable","next"}` |
| `GET /api/admin/users/{id}/journal` | `{"actions","views"}` |
| `POST /api/admin/users/{id}/actions/{action}` | `{"journalId","result"}` |

`events` merges the audit events of users, cards, drive, billing and assistant, newest first.
`service` and `kind` take comma-separated lists. Pass `next.before` and `next.beforeId` back to
read the next page.

### Actions

Body: `{"reason": "3 to 500 characters", ...}`. Every action is written to the journal before it
runs (`pending`) and finished as `ok` or `failed` with the error.

| action | extra fields | upstream |
|---|---|---|
| `block` | | users: block, revoke all sessions and agent tokens |
| `unblock` | | users |
| `revoke_session` | `sessionId` | users |
| `revoke_sessions` | | users |
| `revoke_token` | `tokenId` | users |
| `delete_account` | `confirm` = the user id | users: the full account deletion flow |
| `unpublish_deck` | `deckId` | cards: make the deck private |
| `delete_deck` | `deckId` | cards |
| `set_quota` | `quotaBytes` or `clearQuota: true` | drive: per-user quota override |
| `delete_file` | `fileId` | drive |
| `grant_plan` | `plan` (`plus`, `pro`), `until` (RFC 3339) | billing: a paid plan without a charge that ends at `until` |
| `cancel_subscription` | | billing: cancel at period end |
| `end_subscription` | | billing: end the period now |
| `reset_ai_budget` | | assistant: forget today's AI spend |

An admin cannot block or delete themselves. Errors: 400 bad input, 404 unknown user or object,
409 the upstream refused the change, 503 the upstream did not answer.

## Journal

`admin_actions` keeps every action with the admin id, the target id and a snapshot of the target's
display name, the reason, the parameters and the outcome. It is the admin's record, not the user's
data, so it stays after the account is deleted. `admin_views` records which sections an admin
opened and is purged after `MNEME_JOURNAL_KEEP_VIEWS`.

## Visits

`POST /api/visits` is the only route open to guests. The web app sends
`{"path", "referrer", "automated"}` (at most 2 KiB, unknown fields refused) on each new route; the
answer is always 204. The gateway passes it through `(visitor)`, which asks `/auth/visitor` and adds
`X-User-ID` only for a valid session, and sets `X-Client-IP` to the client IP it trusts
(`CF-Connecting-IP` behind Cloudflare). The country comes from `CF-IPCountry`.

The handler reads the visitor id from the `mneme_visitor` cookie or sets a new random one, drops the
query string, masks `/shared/*` and `/connect/*`, keeps only origin and path of a foreign referrer and
flags bots. Over the per-IP rate limit it records nothing and still answers 204.

| route (admin) | answer |
|---|---|
| `GET /api/admin/visits/summary?days=` | totals, `daily` (in `X-Timezone`), top `paths`, `referrers`, `countries`; days 1 to 90, default 30 |
| `GET /api/admin/visitors?kind=&ip=&before=&beforeId=&limit=` | `visitors`, `next`; `kind` is `guests`, `users` or `bots`, `ip` a prefix |
| `GET /api/admin/visitors/{id}?before=&limit=` | `visitor`, `views` |
| `GET /api/admin/users/{id}/visits?before=` | the user's `visitors` and their `views` |

Visitors and views are purged after `MNEME_VISITS_KEEP` and deleted with the account
(`Group.DeleteUserData`).

## Config

Shared settings (`MNEME_DATABASE_URL`, HTTP, log, telemetry, auth headers, audit) are in the
root [README](../../README.md). The group reads:

| variable | default | meaning |
|---|---|---|
| `MNEME_JOURNAL_KEEP_VIEWS` | `8760h` | how long view records live |
| `MNEME_JOURNAL_CLEANUP_EVERY` | `24h` | view purge interval |
| `MNEME_VISITS_KEEP` | `2160h` | how long visitors and page views live (at least 24h) |
| `MNEME_VISITS_CLEANUP_EVERY` | `1h` | visit purge interval |
| `MNEME_VISITS_COOKIE_NAME` | `mneme_visitor` | visitor cookie |
| `MNEME_VISITS_COOKIE_MAX_AGE` | `8760h` | visitor cookie lifetime |
| `MNEME_VISITS_COOKIE_SECURE` | `true` | Secure flag of the cookie |
| `MNEME_VISITS_CLIENT_IP_HEADER` | `X-Client-IP` | header the gateway fills with the client IP |
| `MNEME_VISITS_COUNTRY_HEADER` | `CF-IPCountry` | country header from Cloudflare |
| `MNEME_VISITS_RATE_LIMIT` | `60` | beacons per IP per window |
| `MNEME_VISITS_RATE_WINDOW` | `1m` | rate limit window |
