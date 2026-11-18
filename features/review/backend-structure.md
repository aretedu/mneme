# Backend structure

Module `cards/internal/review`.

| endpoint | what |
| --- | --- |
| `GET /api/review/queue?deckId=&limit=` | due then new cards; `limit` 1..100, default 20 |
| `POST /api/review/cards/{id}` | `{"grade":"again"\|"hard"\|"good"\|"easy"}` → new state |
| `GET /api/review/stats?deckId=&days=` | per-day reviews, again, new, today, retention; `days` 1..365, default 30 |

`X-Timezone` with an unknown zone is 400. Config: `MNEME_REVIEW_DATABASE_URL`,
`MNEME_REVIEW_NEW_CARDS_PER_DAY`, `MNEME_REVIEW_MAX_BODY_BYTES`.
