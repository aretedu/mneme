# Frontend structure

- `ReviewView.tsx`: due and «давно не бачені» modes, one card at a time with
  `DocView`, «ще раз» / «знаю» buttons, swipe, keys, a done screen.
- `ReviewSettings.tsx`: deck settings → повторення (algorithm, desired
  retention for FSRS, retiring after N «знаю»).
- `CardsView.tsx`: «вивчена» tag, «бачили N днів тому», «повернути в
  повторення» from `GET /api/review/states`.
- `StatsView.tsx`: bar charts of the last days, today's numbers, retention.
- `web/src/lib/review.ts`: `startSession`, `advance`, `gradeForKey`,
  `formatInterval`, `formatSeen`, `ALGORITHMS`, `shuffleSession`.
- `HomePage.tsx` uses stats with `deckId=null` for today and the last week.
