# End-to-end flow

1. The owner grants the role once: `task infra:admin:grant -- <email|id>` runs
   `mneme admin grant` in the app container. `/api/users/me` now returns `role: admin`
   and the account menu shows «адмінка».
2. `/admin` lists accounts with search by name, email or id, plan and state
   (`GET /api/admin/users?q=`). Caddy runs `(admin_only)`: `/auth/admin` answers 403 unless the
   session user is an admin; the admin group checks `X-User-Role` again.
3. A row opens `/admin/u/{id}`. The overview asks users, cards, drive, billing and assistant in
   parallel; a group whose call fails is listed in `unavailable` and the rest renders.
4. Tabs load their own section: tokens (sessions, agent tokens, AI days and calls), actions (merged
   audit events with a group filter and a cursor), decks and cards (cards rendered read-only),
   files, billing, chat, admin journal. Each load records a view in the journal.
5. An action opens a dialog with a reason (3–500 characters); deleting the account also needs the
   user id typed in. The admin group writes a pending journal entry, calls the group with
   `x-audit-actor: admin:<id>`, then marks the entry ok or failed.
6. The group applies the action and records an audit event whose actor is the admin, so the
   user's timeline shows «адмін …».
7. Blocking revokes sessions and agent tokens; `/auth/session`, `/auth/agent` and Google sign-in
   refuse the account until it is unblocked.
