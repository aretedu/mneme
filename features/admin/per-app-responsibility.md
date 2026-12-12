# Per-app responsibility

| repo | responsibility |
|---|---|
| kit | `audit` (events, store, janitor, gRPC `ListEvents`, actor metadata), `auth.IsAdmin`/`RequireAdmin`, role header |
| contracts | `mneme.<svc>.v1.AdminService` for five services, `mneme.audit.v1.AuditService` |
| users | role and block columns, CLI, `/auth/admin`, `X-User-Role`, refusing blocked accounts, account reads and actions |
| cards | library summary, folders, decks, deck cards with review state, review log, hide and delete deck |
| drive | storage and quota override, file list, delete file |
| billing | billing account (subscription, payments, checkouts), plans for many users, grant plan, cancel, end period |
| assistant | AI usage by day and `ai_calls`, conversations, messages, reports, reset AI budget; reports for admins |
| admin | REST aggregation, actions with reasons, journal of actions and views |
| infra | `admin` database and service, audit migrate jobs per database, `(admin_only)` in Caddy, `task admin:grant` |
| web | `/admin` pages, action dialogs, «адмінка» link for admins |
