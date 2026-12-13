---
id: adr-0014-pluggable-review-schedulers
type: adr
title: Pluggable review schedulers per deck
summary: Review supports FSRS-5 (default), SM-2 and Leitner chosen per deck; cards can retire after N good answers; every answer is logged with the state in one transaction.
tags: [decision, review, cards]
related: [cards-review]
sources: [internal/cards/review/domain, internal/cards/review/adapter/out/postgres/repository.go, internal/cards/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
decision: accepted
---
# ADR-0014: Pluggable review schedulers per deck

Date: 2026-11-29 · Decision: accepted · Deciders: project owner

## Context
SM-2 with four grades shipped on 2026-11-11. The owner wanted modern scheduling and to stop reviewing known cards.

## Decision
`review_settings` row per user and deck (`auto` = `MNEME_REVIEW_ALGORITHM`, default `fsrs`).
`retireAfter` 0..20, default 0 = never (so nothing changes silently). `stale` queue mode shows the
least recently reviewed cards. `review_log` stores grade, intervals, ease, stability, difficulty
(`repository.go::Record`, one transaction) so FSRS weights can be fitted later.

## Revisit when
Enough review_log exists to fit per-user FSRS weights; per-deck new-card limits are requested.
