# Backend structure

Module `internal/cards/review`.

| endpoint | what |
| --- | --- |
| `GET /api/review/queue?deckId=&limit=&mode=` | `mode=due` (default): due then new cards; `mode=stale`: reviewed cards by last review, oldest first; `limit` 1..100 |
| `POST /api/review/cards/{id}` | `{"grade":"again"\|"hard"\|"good"\|"easy"}` → new state |
| `POST /api/review/cards/{id}/restore` | puts a retired card back into the daily queue |
| `GET /api/review/states?deckId=` | states of the reviewed cards of a deck |
| `GET/PUT /api/review/settings?deckId=` | `{"algorithm","retireAfter","retention"}`; the response adds `effective`, `custom`, `algorithms` |
| `GET /api/review/stats?deckId=&days=` | per-day reviews, again, new, today, retention |

Schedulers live in `domain` behind `Scheduler.Next`; `domain.Review` applies
one and handles the streak and retiring. Config: `MNEME_REVIEW_DATABASE_URL`,
`MNEME_REVIEW_NEW_CARDS_PER_DAY`, `MNEME_REVIEW_ALGORITHM`,
`MNEME_REVIEW_RETIRE_AFTER`, `MNEME_REVIEW_RETENTION`,
`MNEME_REVIEW_MAX_BODY_BYTES`.
