# Frontend structure

- `web/src/components/AdminPage.tsx` — account list with search, plan, admin and blocked tags.
- `web/src/components/AdminUserPage.tsx` — header and tabs: overview, tokens, actions, decks and
  cards (cards via `DocView`), files, billing, chat, admin journal.
- `web/src/components/AdminAction.tsx` — action button and dialog with reason, plan and date,
  quota, or typed id confirmation.
- `web/src/lib/admin.ts` — types of the JSON parts (`num()` accepts int64 as a number or string), labels, formatting.
- `web/src/admin.css` — styles.
- Routes `/admin[?q=]` and `/admin/u/{id}[/{tab}]` in `web/src/lib/route.ts`; `AccountMenu`
  shows «адмінка» when `/api/users/me` has `role: admin`.
