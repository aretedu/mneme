# End-to-end flow

## Review a deck

1. `/deck/<id>/review` → `ReviewView` calls
   `GET /api/review/queue?deckId=&limit=` with `X-Timezone`.
2. review `Queue` reads review states and the deck's cards (through the app
   bridge to cards), puts due cards first (oldest due first), then new cards up
   to the daily limit; returns `due`, `new`, `newTotal`.
3. The learner turns a card (front → back, cloze gaps revealed) and grades it;
   `POST /api/review/cards/{id} {grade}`.
4. `Answer` loads the state and the deck's settings, runs the chosen scheduler
   (`domain.Review`), updates the streak and retires the card when it reaches
   `retireAfter`, then in one transaction upserts `review_states` and appends
   `review_log`.
5. `web/src/lib/review.ts` advances the session. When the batch is used up,
   `ReviewView` asks for the next queue; an "again" card is due again in 10
   minutes and shows up in a later batch.

## Long unseen cards

1. The «давно не бачені» button switches `ReviewView` to
   `GET /api/review/queue?mode=stale`.
2. The queue holds every reviewed card of the deck, retired ones included,
   oldest review first; each card shows «бачили N днів тому».
3. Answers go through the same `Answer`; «ще раз» on a retired card brings it
   back to the daily queue.

## Settings

Deck settings → повторення → `GET/PUT /api/review/settings?deckId=`. A deck
without a saved row uses the service defaults (`custom: false`); «за
замовчуванням» follows `MNEME_REVIEW_ALGORITHM` even after saving.

## Statistics

1. `/deck/<id>/stats` or the home page → `GET /api/review/stats?deckId=&days=`.
2. `Stats` aggregates `review_log` per local day: reviews, again, new cards;
   retention is the share of non-again answers on cards that were not new.
