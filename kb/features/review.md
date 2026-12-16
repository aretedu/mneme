---
id: review
type: feature
title: Review (spaced repetition)
summary: Due cards plus a daily limit of new ones, two grades in the UI, FSRS, SM-2 or Leitner per deck, retiring after N good answers, the long-unseen mode, and statistics per user day.
tags: [feature, review, srs, statistics]
related: [cards-context, cards-review, adr-0014-pluggable-review-schedulers, x-timezone-days, cards-and-plugins, decks-and-folders]
sources: [internal/cards/review/module.go, internal/cards/review/usecase/service.go::Queue, internal/cards/review/domain, internal/cards/review/adapter/in/rest, internal/cards/bridge.go::reviewCards, web/src/components/ReviewView.tsx, web/src/lib/review.ts::startSession, web/src/components/StatsView.tsx, web/src/lib/stats.ts]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Review (spaced repetition)

mneme shows the cards due today plus a limited number of new cards; the learner turns each card and
grades it, and the deck's scheduler plans the next review. Cards answered «знаю» enough times in a
row can retire; «давно не бачені» brings back the oldest-reviewed cards. A statistics tab shows
reviews per day, new cards and retention. Status: shipped; FSRS uses the published default weights,
per-user weight fitting from the log is not done.

## Rules

- The UI has «ще раз» (again) and «знаю» (good) with swipe left and right; the API also takes hard and easy.
- Scheduler per deck (deck settings → повторення) or «за замовчуванням» (`MNEME_REVIEW_ALGORITHM`, default `fsrs`):
  - FSRS-5: per-card stability and difficulty; the interval makes the chance to recall equal the
    deck's retention (70–97 %, default 90 %); same-day repeats use the short-term formula.
  - SM-2: ease starts at 2.5, minimum 1.3; good gives 1 → 6 → interval × ease.
  - Leitner: boxes of 1, 3, 7, 14, 30, 60, 120, 240 days; good moves one box up, again to the first.
  - Switching keeps history: FSRS starts from the SM-2 interval and ease of a card without FSRS state.
- Retire after N good answers in a row (0 = never, default; at most 20); the card stays in the deck;
  again resets the streak. The cards tab shows «вивчена» and «повернути в повторення».
- New cards per day: `MNEME_REVIEW_NEW_CARDS_PER_DAY`, default 20.
- "Today" is the user's day from `X-Timezone` ([x-timezone-days](../gotchas/x-timezone-days.md)).
- Every answer is logged with algorithm, stability and difficulty, for statistics and future fitting.
- A card without state is new; deleting a card deletes its state and log; deleting a deck deletes its settings.

## Flows

Review a deck:
1. `/deck/<id>/review` → `ReviewView` → `GET /api/review/queue?deckId=&limit=` with `X-Timezone`.
2. `Queue` reads states and the deck's cards (through `bridge.go::reviewCards`): due first, oldest
   due first, then new cards up to the daily limit; returns `due`, `new`, `newTotal`.
3. The learner grades: `POST /api/review/cards/{id} {grade}`.
4. `Answer` loads state and deck settings, runs the scheduler, updates the streak, retires at
   `retireAfter`, then upserts `review_states` and appends `review_log` in one transaction.
5. `web/src/lib/review.ts` advances the session and fetches the next queue when the batch ends.

Long unseen: «давно не бачені» → `GET /api/review/queue?mode=stale`: every reviewed card, retired
included, oldest review first, with «бачили N днів тому»; again on a retired card un-retires it.
The UI offers it only on the empty and done screens of the regular review; while it runs, a chip in
the review head returns to the regular queue. The card itself carries no badges or hints.

Settings: `GET/PUT /api/review/settings?deckId=`; without a row the defaults apply (`custom: false`);
«за замовчуванням» follows `MNEME_REVIEW_ALGORITHM` even after saving.

Statistics: `GET /api/review/stats?deckId=&days=` aggregates `review_log` per local day: reviews,
again, new; retention is the share of non-again answers on cards that were not new. The home page
calls it without a deck.

## Entry points

- `internal/cards/review/usecase/service.go`: queue, answer, statistics; `review/domain`: state,
  grades, schedulers, retiring.
- `internal/cards/bridge.go::reviewCards`: how review reads cards without importing the cards module.
- Web: `ReviewView.tsx`, `lib/review.ts::startSession` (session state, grade keys, interval labels),
  `StatsView.tsx`, `lib/stats.ts`.

## Integration

| with | how |
|---|---|
| cards | `reviewCards` lists cards; `cards.OnDelete(review.Forget)` |
| decks | deck deletion → cards deletion → review forget; `decks.OnDelete(review.ForgetDeck)` drops settings |
| cards-and-plugins | `cloze` stays hidden on the front during review |

## Gotchas

- The new-card limit counts over the cards the queue is built from (one deck or all decks), not
  globally across separate deck queues.
- Again schedules the card 10 minutes ahead on the server; the client does not re-queue it, so in a
  short session it shows up only after a later queue fetch.
- Copying a deck from the registry does not copy review progress.
