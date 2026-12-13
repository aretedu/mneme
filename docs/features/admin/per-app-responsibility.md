# Per-app responsibility

| part | responsibility |
|---|---|
| kit | `audit` (events, store, janitor, list, actor in context), `auth.IsAdmin`/`RequireAdmin`, role header |
| internal/mneme | admin ports over users, cards, drive, billing, assistant and their audit stores |
| users | role and block columns, CLI, `/auth/admin`, `X-User-Role`, refusing blocked accounts, account reads and actions |
| cards | library summary, folders, decks, deck cards with review state, review log, hide and delete deck |
| drive | storage and quota override, file list, delete file |
| billing | billing account (subscription, payments, checkouts), plans for many users, grant plan, cancel, end period |
| assistant | AI usage by day and `ai_calls`, conversations, messages, reports, reset AI budget; reports for admins |
| admin | REST aggregation, actions with reasons, journal of actions and views |
| infra | `admin` schema, audit migrations per schema, `(admin_only)` in Caddy, `task infra:admin:grant` |
| web | `/admin` pages, action dialogs, «адмінка» link for admins |
