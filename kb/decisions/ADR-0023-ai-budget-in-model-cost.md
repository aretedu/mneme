---
id: adr-0023-ai-budget-in-model-cost
type: adr
title: AI use is limited by a daily budget in model cost, shown as a percent
summary: One daily AI budget per person, in micro-dollars from the plan, shared by editor and chat; every Jev, Claude and Gemini call is priced by its tokens; people see only the percent used.
tags: [decision, billing, assistant, ai, limits]
related: [adr-0021-provider-neutral-billing, adr-0022-jev-first-gate, assistant-group, billing-group, adr-0035-sonnet-leads-the-chat]
sources: [internal/assistant/usage/usecase/service.go, internal/assistant/usage/adapter/meter/meter.go, internal/assistant/usage/domain/domain.go, internal/billing/billing.go, internal/assistant/README.md]
status: active
confidence: verified
last_verified: 2026-12-06@0000000
decision: accepted
---
# ADR-0023: AI use is limited by a daily budget in model cost, shown as a percent

Date: 2026-12-06 · Decision: accepted · Deciders: project owner

Amounts changed on 2026-12-17 by [ADR-0035](ADR-0035-sonnet-leads-the-chat.md): free $0.20, plus $1, pro $3 a day, cached tokens priced lower; the mechanism stands.

## Context
Plans gave a number of editor requests and chat messages per day. A request's cost varies a lot:
small talk is one Jev call, a deck action is several Jev gates plus Haiku, a retry runs on Sonnet
(twenty times Haiku), an editor run on a large deck writes the whole document. Counting requests
let the expensive ones through at the price of cheap ones. The editor counter also lived in memory
and reset on restart. The owner asked to count usage as a percent, not as messages.

## Decision
- billing gives each plan `ai_daily_micros` (free 10000 = $0.01, plus 30000, pro 100000); the
  per-request fields of `Entitlements` are reserved.
- The assistant `usage` module keeps micro-dollars spent per person and UTC day in Postgres.
  Every model client is wrapped in a meter that prices the reported tokens with
  `MNEME_USAGE_PRICES` and charges the person bound to the request context, also for failed or
  refused calls.
- The editor and the chat share the budget. They ask `usage` to begin before any work; a used-up
  budget is 429. The check is only before a request, so one request may go past 100 %.
- People see the percent used and when it renews (`GET /api/assistant/usage`), never dollars.

## Consequences
- Expensive work uses the budget faster; cheap chat stays cheap. Plan prices cover the maximum:
  a month at the daily cap is $0.90 for plus and $3 for pro.
- The Jev gate costs about $0.0005 per chat message (≈12k input tokens), so the free budget is
  about twenty small-talk messages a day; shorter Jev question sets buy more messages.
- Prices are configuration and must follow provider price changes; an unknown model is charged
  the fallback price with a warning.
- Calls without a bound person (evals) are free; a new AI entry point must call `Begin`, or it
  is unmetered.

## Alternatives considered
- Weights per request type (chat 1 %, editor 3 %): predictable but blind to document size,
  retries and model choice.
- Separate budgets for editor and chat: two meters for one bill; people think of «AI» as one.
- Rolling 5-hour plus weekly windows: smoother for heavy days, harder to explain; the owner kept
  a day.

## Revisit when
Free users run out before finishing ordinary work, AI cost per paying user nears the plan price,
or a provider bills something tokens do not show (images, tools, search).
