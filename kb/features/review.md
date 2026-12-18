---
id: review
type: feature
title: Review (spaced repetition)
summary: Saved review passes per deck that resume anywhere, with undo and restart; due and new cards, three grades, FSRS, SM-2 or Leitner, retiring with recall, «перевірити ще» rounds.
tags: [feature, review, srs, statistics]
related: [cards-context, cards-review, adr-0014-pluggable-review-schedulers, x-timezone-days, cards-and-plugins, decks-and-folders]
sources: [internal/cards/review/module.go, internal/cards/review/usecase/service.go::Queue, internal/cards/review/usecase/session.go, internal/cards/review/domain/session.go, internal/cards/review/adapter/out/postgres/sessions.go, internal/cards/review/adapter/in/rest, internal/cards/bridge.go::reviewCards, web/src/components/ReviewView.tsx, web/src/lib/review.ts::sessionProgress, web/src/components/StatsView.tsx, web/src/lib/stats.ts]
status: active
confidence: verified
last_verified: 2026-12-18@99b0bb7
---
# Review (spaced repetition)

mneme shows the cards due today plus a limited number of new cards; the learner turns each card and
grades it, and the deck's scheduler plans the next review. Cards answered «знаю» enough times in a
row can retire and come back now and then. The pass is saved on the server, so leaving the page,
another device or a month away resumes it at the same card; the last answers can be taken back and
the pass started again. «перевірити ще» goes through the whole deck once more. A statistics tab shows
reviews per day, new cards and retention. Status: shipped; FSRS uses the published default weights,
per-user weight fitting from the log is not done.

## Rules

- The UI has two answers: «не знаю» (again; 1, ←, swipe left) and «знаю» (good; 2, →, Enter, swipe
  right). The API also takes hard and easy; hard is a recall, not a lapse, and also comes back.
- «не знаю» puts the card back three cards later in the same pass until it gets «знаю»; a repeat is
  not counted twice in «повторено». A third «знаю, але ще» answer was tried and dropped: in a pass it
  behaved exactly like «не знаю».
- One saved pass per user and deck (`review_sessions`): a due pass from the queue or a round over
  every card. It ends only when every card got «знаю»; cards deleted or moved out drop from it.
- Undo (↶, Backspace, Ctrl/Cmd+Z) takes back the last answer, any number of times back to the start
  of the pass: the card's state before the answer comes back and its log entry is deleted. There is no
  redo: answering the returned card again is the redo.
- «почати знову» asks first, then takes back every answer of the pass and starts the same kind of pass.
  It is offered only while cards are left; the done screen has «перевірити ще» and undo only.
- Undo skips a card answered elsewhere since (another tab or pass moved its `reviewedAt`): the pass
  steps back, that newer answer stays.
- Scheduler per deck (deck settings → повторення) or «за замовчуванням» (`MNEME_REVIEW_ALGORITHM`, default `fsrs`):
  - FSRS-5: per-card stability and difficulty; the interval makes the chance to recall equal the
    deck's retention (70–97 %, default 90 %); same-day repeats use the short-term formula.
  - SM-2: ease starts at 2.5, minimum 1.3; good gives 1 → 6 → interval × ease.
  - Leitner: boxes of 1, 3, 7, 14, 30, 60, 120, 240 days; good moves one box up, again to the first.
  - Switching keeps history: FSRS starts from the SM-2 interval and ease of a card without FSRS state.
- Retire after N good answers in a row (0 = never, default; at most 20); the card stays in the deck;
  again resets the streak. The cards tab shows «вивчена» and «повернути в повторення», and no
  last-seen dates.
- Recall: a retired card unseen for `MNEME_REVIEW_RECALL_AFTER_DAYS` (30) joins the due queue after
  the due cards, oldest review first, at most `MNEME_REVIEW_RECALLS_PER_DAY` (5) per user day counted
  from states (`State.WasRecalledSince`); «знаю» keeps it retired, «не знаю» returns it to the schedule.
- New cards per day: `MNEME_REVIEW_NEW_CARDS_PER_DAY`, default 20.
- "Today" is the user's day from `X-Timezone` ([x-timezone-days](../gotchas/x-timezone-days.md)).
- Every answer is logged with algorithm, stability and difficulty, for statistics and future fitting.
- A card without state is new; deleting a card deletes its state and log; deleting a deck deletes its settings.

## Flows

Review a deck:
1. `/deck/<id>/review` → `ReviewView` → `GET /api/review/session?deckId=` with `X-Timezone`.
2. `Session` resumes an unfinished pass; otherwise `plan` builds the due queue from states and the
   deck's cards (through `bridge.go::reviewCards`): due first, oldest due first, then recalled retired
   cards, then new cards up to the daily limit, and a new due pass is stored. With nothing due, a pass
   finished today stays on the done screen with undo.
3. The learner grades: `POST /api/review/session/answer {cardId, grade}`; a card that is not the
   current one gets 409 and the page reloads the pass.
4. `AnswerInSession` runs the scheduler like `Answer`, then one transaction upserts `review_states`,
   appends `review_log`, saves the pass (version check) and adds an undo step with the state before.
5. Every response is the pass view: counters and the next three cards; the web keeps no queue.

Undo and restart: `POST /api/review/session/undo` / `restart` → `UndoStep` / `RevertSession` restore
states and delete log entries in one transaction.

One more round: «перевірити ще» on the empty and done screens → `POST /api/review/session/round`:
every card of the deck, seen ones oldest review first, then new ones in deck order. Every pass shows one
«залишилось» counter and a «не знаю» counter for the repeats; the UI never says «нові» about cards (the
stats page says «вперше»). There is no mode switch and the card carries no badges, hints or last-seen
dates.

Settings: `GET/PUT /api/review/settings?deckId=`; without a row the defaults apply (`custom: false`);
«за замовчуванням» follows `MNEME_REVIEW_ALGORITHM` even after saving.

Statistics: `GET /api/review/stats?deckId=&days=` aggregates `review_log` per local day: reviews,
again, new; retention is the share of non-again answers on cards that were not new. The home page
calls it without a deck.

## Entry points

- `internal/cards/review/usecase/service.go`: queue, answer, statistics; `usecase/session.go`: passes,
  undo, restart, rounds; `review/domain`: state, session, grades, schedulers, retiring.
- `adapter/out/postgres/sessions.go`: pass and undo steps in transactions with the state and log.
- `internal/cards/bridge.go::reviewCards`: how review reads cards without importing the cards module.
- Web: `ReviewView.tsx`, `lib/review.ts` (progress, grade and undo keys), `StatsView.tsx`, `lib/stats.ts`.

## Integration

| with | how |
|---|---|
| cards | `reviewCards` lists cards; `cards.OnDelete(review.Forget)` |
| decks | deck deletion → cards deletion → review forget; `decks.OnDelete(review.ForgetDeck)` drops the pass and settings |
| transfer | splitting a deck copies its review settings to the new parts; moved cards keep their states |
| cards-and-plugins | `cloze` stays hidden on the front during review |

## Gotchas

- The new-card limit counts over the cards the queue is built from (one deck or all decks), not
  globally across separate deck queues.
- Again schedules the card 10 minutes ahead on the server; the pass repeats it three cards later
  itself, so the server copy matters only for the next due queue.
- A «перевірити ще» answer on a card that is not due yet still runs the scheduler: FSRS discounts it by
  the short elapsed time, SM-2 and Leitner grow the interval as for a due card.
- A pass holds card ids, not a snapshot: a card edited mid-pass shows its new text.
- Copying a deck from the registry does not copy review progress.
