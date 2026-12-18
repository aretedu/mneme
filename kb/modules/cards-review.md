---
id: cards-review
type: module
title: cards review
summary: Spaced repetition: FSRS-5, SM-2 or Leitner per deck, retire after N good answers with daily recall of long-unseen ones, saved passes with undo and restart, new-card limit, stats by browser timezone.
tags: [module, cards, review, srs]
related: [adr-0014-pluggable-review-schedulers, cards-group, x-timezone-days]
sources: [internal/cards/review/domain/fsrs.go, internal/cards/review/domain/sm2.go, internal/cards/review/domain/leitner.go, internal/cards/review/domain/session.go, internal/cards/review/adapter/out/postgres/repository.go, internal/cards/review/adapter/out/postgres/sessions.go, internal/cards/review/adapter/out/postgres/migrations/000005_create_review_sessions.up.sql, web/src/components/ReviewView.tsx]
status: active
confidence: verified
last_verified: 2026-12-18@99b0bb7
---
# cards review

Responsibility: when a card is shown next. Schedulers are pure functions in `review/domain`
(`fsrs.go`, `sm2.go`, `leitner.go`); algorithms and parameters are in `internal/cards/README.md` and
[review](../features/review.md).

## Invariants
- `again` brings a card back in 10 minutes under every algorithm and counts a lapse when it had been learned.
- State update and `review_log` insert happen in one transaction (`repository.go::Record`).
- `retireAfter` 0 = never (default); `again` resets the streak and un-retires; restore endpoint does the same.
- FSRS takes over SM-2 states by mapping interval → stability and ease → difficulty.
- "Today" is the day in `X-Timezone` (UTC when absent, 400 when unknown); the web sends it on every request.
- New-card limit (`MNEME_REVIEW_NEW_CARDS_PER_DAY`, default 20) counts over the cards the queue is built from.
- Recall: retired cards unseen for `MNEME_REVIEW_RECALL_AFTER_DAYS` (30) join the due queue, at most
  `MNEME_REVIEW_RECALLS_PER_DAY` (5) per day; a recall today is a retired state reviewed today after it retired.
- A pass (`review_sessions`, one per user and deck) changes only under its `version`; a stale write is
  a 409. Each answer in a pass writes state, log, pass and undo step (`review_session_steps`) in one
  transaction (`sessions.go::RecordStep`).
- Undo and restart revert a step only while the card's `reviewedAt` still equals the step's; a newer
  answer elsewhere wins.
- Tests: `internal/cards/review/domain/*_test.go` (scheduler, state, session, stats, grade),
  `usecase/session_test.go`, `adapter/out/postgres/sessions_test.go` (needs `MNEME_REVIEW_TEST_DATABASE_URL`).

## Status
Done 2026-11-29 (bab724f); saved passes, undo and restart 2026-12-18. Open: FSRS weight fitting from review_log; per-deck new-card limit;
concurrent answers to one card are last-write-wins; copied decks start without progress.
