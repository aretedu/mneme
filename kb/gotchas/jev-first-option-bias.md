---
id: jev-first-option-bias
type: gotcha
title: Jev leans to the first choice option
summary: A Jev choice question favours the option listed first; ask the route twice in reversed order and average, and keep both questions when trimming tokens.
tags: [gotcha, ai, jev]
related: [adr-0020-assistant-chat-triage, ai-library]
sources: [assistant/internal/concierge/adapter/out/classifier/classifier.go::Questions, assistant/internal/concierge/adapter/out/classifier/classifier.go::FromVerdict, https://docs.typesafe.ai]
status: active
confidence: inferred
last_verified: 2026-12-01@cdea5ca
---
**Symptom:** borderline messages drift to whatever route is listed first (`ui_bug`).

**Cause:** TypeSafe documents an ordering bias in choice questions.

**Fix:** questions `route` and `route_reversed` with opposite option order; `FromVerdict` averages
the probabilities. The eval reports how often the two orders disagree.

**Detect earlier:** `task eval` in assistant prints `order disagreement`; a jump after a prompt
change means the options are too close.
