---
id: adr-0037-haiku-leads-sonnet-on-demand
type: adr
title: Haiku leads the chat, Sonnet answers an unhappy person
summary: Claude Haiku answers every chat message; Sonnet takes only the message where Jev finds the person unhappy with the last answer, and stalled runs; the system prompt is cached across messages.
tags: [decision, ai, assistant, jev, claude, billing]
related: [assistant-chat, adr-0035-sonnet-leads-the-chat, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, billing]
sources: [internal/assistant/concierge/usecase/gate.go::Service.unhappy, internal/assistant/concierge/adapter/out/classifier/classifier.go::unhappyQuestion, internal/assistant/concierge/adapter/out/agent/agent.go::system, internal/assistant/concierge/config/config.go, internal/assistant/concierge/domain/policy.go::Harmless]
status: active
confidence: verified
last_verified: 2026-12-17@e252fe6
decision: accepted
---
# ADR-0037: Haiku leads the chat, Sonnet answers an unhappy person

Date: 2026-12-17 · Decision: accepted · Deciders: owner

## Context
With Sonnet first ([ADR-0035](ADR-0035-sonnet-leads-the-chat.md)) a day of ten short messages in
production cost $0.12 of the $0.20 free budget. A greeting cost about $0.025. The system prompt held
a random data marker, so no message read the prompt cache and each one paid 9 000 input tokens at the
cache-write price. The owner asked for Haiku, with Sonnet only when the person is not satisfied.

## Decision
- `claude-haiku-5-5` ($0.10/$0.50 per million tokens, Sonnet is $2/$10) runs every message with the
  same prompt, tools and gates. The rest of ADR-0035 stands.
- Jev gets one more question when the conversation has an earlier answer: is the person unhappy with
  what the assistant just said or did. From 0.60 that one message goes to `claude-sonnet-5-5`; the
  next one is Haiku's again. A stalled run is retried on Sonnet, not on Opus.
- The marker code moved from the system prompt to the end of the last message, so the system prompt
  and tools are equal in every run and are cached across messages.
- The reply gate never hides a reply over topic or tone; «promises» asks only about false claims and
  unconditional promises.

## Consequences
- Live on 2026-12-17, Claude plus Jev: greeting about $0.001, a 10-card deck $0.0015, advice or an
  explanation about $0.0015, an objection handled by Sonnet $0.02–0.06.
- Haiku makes more factual mistakes in decks: a deck about poets had one wrong title and one wrong
  birth year. Sonnet fixed them only after the person objected.
- A prompt over 100 000 tokens costs five times more on Haiku; the price list does not know this.

## Alternatives considered
- Sonnet with a working cache: a greeting about $0.005, still several times more than Haiku.
- Sonnet for every new deck: better facts, but decks are most of the cost.

## Revisit when
People often object to facts in new decks (`mneme.concierge.retries` with `unhappy`), or prices change.
