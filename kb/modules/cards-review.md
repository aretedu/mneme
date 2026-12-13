---
id: cards-review
type: module
title: cards review
summary: Spaced repetition: FSRS-5, SM-2 or Leitner per deck, retire after N good answers, due and stale queues, daily new-card limit, stats by browser timezone, review_log in the same transaction.
tags: [module, cards, review, srs]
related: [adr-0014-pluggable-review-schedulers, cards-group, x-timezone-days]
sources: [internal/cards/review/domain/fsrs.go, internal/cards/review/domain/sm2.go, internal/cards/review/domain/leitner.go, internal/cards/review/adapter/out/postgres/repository.go, web/src/components/ReviewView.tsx]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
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
- Tests: `internal/cards/review/domain/*_test.go` (scheduler, state, stats, grade).

## Status
Done 2026-11-29 (bab724f). Open: FSRS weight fitting from review_log; per-deck new-card limit;
concurrent answers to one card are last-write-wins; copied decks start without progress.
