# Frontend structure

- `ReviewView.tsx`: fetches the queue, shows one card at a time with `DocView`,
  turn and grade buttons, keys 1–4, a done screen; empty queue sends the user
  back to the cards tab.
- `StatsView.tsx`: bar charts of the last days, today's numbers, retention.
- `web/src/lib/review.ts`: `startSession`, `advance`, `gradeForKey`,
  `formatInterval`, `shuffleSession`.
- `web/src/lib/stats.ts`: `dayLabel`, `percent`, `niceMax`, `ticks`.
- `HomePage.tsx` uses stats with `deckId=null` for today and the last week.
