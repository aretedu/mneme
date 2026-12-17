---
id: adr-0035-sonnet-leads-the-chat
type: adr
title: Sonnet leads the chat, Jev only gates and hints
summary: Every chat message goes to Claude Sonnet with the conversation, an action log and a Jev route hint; Jev keeps the injection, write, reply and confirm gates; Wikipedia lookup; budgets raised.
tags: [decision, ai, assistant, jev, claude, billing]
related: [assistant-chat, assistant-context, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, billing]
sources: [internal/assistant/concierge/usecase/service.go::Service.Chat, internal/assistant/concierge/usecase/service.go::hint, internal/assistant/concierge/usecase/service.go::actionLog, internal/assistant/concierge/adapter/out/agent/agent.go::system, internal/assistant/concierge/adapter/out/wiki/wiki.go, internal/assistant/concierge/domain/policy.go::Thresholds.Allows, internal/assistant/usage/domain/domain.go::Price.Micros, internal/billing/billing.go, kit/ai/claude/claude.go]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
decision: accepted
---
# ADR-0035: Sonnet leads the chat, Jev only gates and hints

Date: 2026-12-17 · Decision: accepted · Deciders: owner

Changed on 2026-12-17 by [ADR-0037](ADR-0037-haiku-leads-sonnet-on-demand.md): Haiku answers, Sonnet only for an unhappy person or a stalled run; free budget $0.25. The rest stands.

## Context
On 2026-12-17 the owner called the chat "very dumb", with screenshots. A bare topic
(«відомі укр військові за часів російсько-української війни») split between `request` and
`noise` in Jev and got the clarify template. Haiku then made a 9-card deck with a civilian in it and
an untrue reply. Two corrections («він не військовий») got clarify templates again, because no
route fits an objection and the old prompt said to answer only the latest message. The free budget
($0.01) ran out after four messages; cache reads were billed as full input. The owner had asked
for "freedom" for the model before ([ADR-0020](ADR-0020-assistant-chat-triage.md) did not give it).

## Decision
- Every message that is not injection goes to the agent with the full history (16 turns), the
  page, failed client requests and a one-line Jev hint (top routes, tone, about mneme, severity).
  `claude-sonnet-5-5` with adaptive thinking at effort `medium`; `claude-opus-5-5` for the retry.
- Jev no longer routes, resolves intent or deck, or picks templates. It keeps the
  [ADR-0022](ADR-0022-jev-first-gate.md) gates: injection before the model, a call gate before
  each write, the reply gate, the confirm question for a pending deletion, report duplicates.
- The model files reports with the `report` tool (`ui_bug`, `edge_case`, `feedback`) and writes
  small talk itself. Templates stay only as fallbacks (gate rejection, no model, errors).
- An action log per assistant message (`concierge_messages.actions`): what was created or changed,
  with deck ids. The model sees it after each earlier reply; people never do.
- The model may refine a deck it made in the same run without the call gate. A deletion passes
  the call gate unless Jev finds foreign instructions; the person confirms the scope with the button.
- A `lookup` tool searches uk or en Wikipedia (REST search plus page summary, three results, six
  lookups per run) through `kit/fetch`. The results go to the model between `web-data` markers.
- Cost: cache reads at 0.1× input, cache writes at 1.25×; top-level `cache_control` caches each
  step of a run. Daily budgets: free $0.20, plus $1, pro $3.

## Consequences
- Live check on 2026-12-17: topic → 15–18 card deck without civilians; «10 карток» → a confirmed
  deletion of the extra cards; «да вінчі командував батальйоном, а не бригадою» → the card fixed
  and the mistake owned.
- A message costs $0.04–0.11 (the first deck about $0.09), so free gets about three deck tasks a
  day. With caching, a four-step follow-up cost $0.047 instead of about $0.12.
- The rule "a month at the daily cap stays below the plan price"
  ([ADR-0023](ADR-0023-ai-budget-in-model-cost.md)) no longer holds: plus is $1/month with up to
  $30/month of AI. Prices must change before real payments.
- Wikipedia is a new processor of query text (no user data beyond the query). The chat privacy
  note does not mention it yet.
- The reply gate still rejects some honest replies ("promises" on offers like «можу додати ще»).
  Its question was narrowed, and the eval set has the cases, but there is no live eval run yet.

## Alternatives considered
- Widen the template base: more templates still fail on a correction or a new phrasing.
- Haiku as brain with Sonnet only for understanding: two models disagree about the conversation.
  Haiku also made the factual errors.
- Server-side `web_search`: paid per search and opens any site. Wikipedia covers card facts.

## Revisit when
Gate rejections or cost per paying user rise, the multi-turn eval exists, or plan prices change.
