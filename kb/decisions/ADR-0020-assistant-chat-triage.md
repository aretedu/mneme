---
id: adr-0020-assistant-chat-triage
type: adr
title: Assistant chat triages with Jev and acts with Claude
summary: One chat classifies each message with Jev, decides in plain code, escalates bugs to developers and lets Claude Haiku do deck work via cards AgentService; model clients live in the ai repo.
tags: [decision, ai, assistant, jev, claude]
related: [adr-0035-sonnet-leads-the-chat, assistant-group, ai-library, adr-0012-mcp-agents-and-ai-lock, adr-0013-editor-assistant-proposes-only, jev-first-option-bias, account-deletion-flow]
sources: [internal/assistant/concierge, internal/assistant/concierge/domain/policy.go::Decide, internal/assistant/deckops/deckops.go, kit/ai/ai.go, kb/features/assistant-chat.md]
status: superseded
confidence: verified
last_verified: 2026-12-01@cdea5ca
decision: superseded
---
# ADR-0020: Assistant chat triages with Jev and acts with Claude

Date: 2026-12-01 · Decision: accepted · Deciders: project owner

Superseded on 2026-12-17 by [ADR-0035](ADR-0035-sonnet-leads-the-chat.md): Sonnet reads every message, Jev no longer routes.

## Context
Users need one place to ask for deck work and to report problems. Reports arrive in any mood: an
angry real complaint must reach developers, while gibberish must not. Classification quality is the
main risk, so it has to be measurable and tunable without code changes.

## Decision
- Module `concierge` in the assistant service, own database `assistant`.
- Jev (TypeSafe AI, model pinned `jev-1.14.0`) scores route, tone, «about mneme» and «has target»
  in one request; the route is asked twice in reversed option order and averaged.
- Plain code (`domain.Decide`) picks `ui_bug`, `edge_case`, `business_blocked`, `request`, `noise`
  or one clarifying question. Tone never sets the route; noise needs high confidence and low
  «about mneme». Thresholds are env.
- Claude Haiku (`claude-haiku-5-5`, env) runs deck tools over `deckops.Ops`, the same path as MCP,
  so ownership and the AI lock hold. Deletions only create a pending action the user confirms.
- Replies are Ukrainian templates, not model text; reports go to a DB inbox for an env allowlist of
  developers and an optional webhook with a link only.
- Model clients sit in a separate repo `ai` (`mneme-ai`) behind `Classifier`, `Agent` and
  `Generator` interfaces with fakes, because more AI tools are planned on the platform.
- A labelled eval set (141 messages) gates threshold and prompt changes (`task eval`).

## Consequences
- Tests run without keys; the real quality is known only after `task eval` with a key.
- Account deletion now depends on the assistant (hook before drive).
- Two US processors see chat messages; the chat says so.

## Alternatives considered
- One Claude call that classifies and acts — no calibrated scores, an angry message could trigger
  actions, hard to evaluate.
- Gemini for classification — no per-option probabilities.
- Free-text model replies — less predictable tone, harder to test; templates vary by message id.

## Revisit when
`task eval` shows a real complaint routed to noise, routed accuracy below 0.9 or more than 15%
clarifying questions; or an admin role replaces the developer allowlist.
