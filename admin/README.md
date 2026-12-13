# mneme-admin

Admin console backend. It lets an admin see everything about one user (profile, sign-ins, agent
tokens, AI spend and token counts, events, decks and cards, files, billing, chat) and act on the
account. The service owns no user data: it reads each service through that service's
`mneme.<svc>.v1.AdminService` and `mneme.audit.v1.AuditService` over gRPC and keeps only its own
journal of what admins did and looked at.

Docs: `docs/features/admin`. Modules: `console` (aggregation and REST), `journal` (admin actions
and views).

## Access

- Only users with `role = 'admin'` in the users service. The role is granted from the CLI only:
  `users admin grant <email|id>` (in infra: `task admin:grant -- <email>`).
- The gateway sends `/api/admin/*` through `forward_auth /auth/admin`, which answers 403 to
  everyone else, and copies `X-User-ID` and `X-User-Role`. The service checks
  `X-User-Role: admin` again on every route.
- Every gRPC call carries `x-audit-actor: admin:<admin id>`, so the events the call causes in other
  services are attributed to the admin.

## HTTP

All routes need an admin. `{id}` is the user id. Read routes answer an object whose keys are
parts; each part is the protobuf JSON of the upstream response (`int64` values are strings,
times are RFC 3339). `unavailable` lists services that did not answer; their parts are missing
and the rest of the page still works.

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

## Config

| variable | default | meaning |
|---|---|---|
| `MNEME_JOURNAL_DATABASE_URL` | required | the `admin` database |
| `MNEME_JOURNAL_KEEP_VIEWS` | `8760h` | how long view records live |
| `MNEME_JOURNAL_CLEANUP_EVERY` | `24h` | view purge interval |
| `MNEME_USERS_GRPC_TARGET` | required | users gRPC |
| `MNEME_CARDS_GRPC_TARGET` | required | cards gRPC |
| `MNEME_DRIVE_GRPC_TARGET` | required | drive gRPC |
| `MNEME_BILLING_GRPC_TARGET` | required | billing gRPC |
| `MNEME_ASSISTANT_GRPC_TARGET` | required | assistant gRPC |
| `MNEME_<SERVICE>_TIMEOUT` | `10s` | per-call timeout for that service |
| `MNEME_AUTH_USER_ID_HEADER` | `X-User-ID` | trusted user header |
| `MNEME_AUTH_ROLE_HEADER` | `X-User-Role` | trusted role header |

Plus the common `MNEME_HTTP_*`, `MNEME_LOG_*` and `MNEME_TELEMETRY_*` settings.

## Development

```bash
task run
task test
task test:integration
task lint
```
