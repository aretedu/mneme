# Data model

- users: `users.role` (`user` | `admin`), `blocked_at`, `blocked_reason`.
- Every service database except `admin`: `audit_events` (user, time, service, kind, actor type and
  id, subject type and id, data ≤4 KiB), migrations table `audit_schema_migrations`, kept
  `MNEME_AUDIT_RETENTION` (365 days), deleted with the account.
- assistant: `ai_calls` (user, time, model, feature `chat`/`jev`, input and output tokens, cost in
  micro-dollars), kept `MNEME_USAGE_KEEP_CALLS` (90 days), deleted with the account.
- admin database `admin`, migrations table `journal_schema_migrations`:
  - `admin_actions` — admin, target id and name snapshot, action, reason, payload, outcome
    (`pending`, `ok`, `failed`), error, start and finish time; kept forever.
  - `admin_views` — admin, target, section, time; kept `MNEME_JOURNAL_KEEP_VIEWS` (1 year).
