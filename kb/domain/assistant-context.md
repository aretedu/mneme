---
id: assistant-context
type: architecture
title: Assistant bounded context
summary: DDD canvas of assistant (core AI deck work, supporting support): aggregates Conversation, PendingAction, Report, AI usage; Jev gates and a Claude-led chat as policies; MCP and SKILL.md as open host.
tags: [architecture, ddd, assistant, ai, aggregates]
related: [context-map, glossary, assistant-group, adr-0035-sonnet-leads-the-chat, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, adr-0012-mcp-agents-and-ai-lock, jev-first-option-bias]
sources: [internal/assistant/concierge/domain/domain.go, internal/assistant/concierge/domain/policy.go, internal/assistant/concierge/usecase/ports.go, internal/assistant/concierge/usecase/service.go, internal/assistant/usage/domain/domain.go, internal/assistant/assistant.go, internal/assistant/skill, internal/assistant/tools]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
---
# Assistant bounded context

Purpose: let people and agents change decks in plain words, and route problems to developers.
Subdomains: AI deck work (core), support (supporting). Code `internal/assistant`, schema
`assistant`. Module wiring: [assistant-group](../modules/assistant-group.md).
Features: [assistant-chat](../features/assistant-chat.md), [ai-agents](../features/ai-agents.md).

## Aggregates

| aggregate | root and parts | invariants | refers by id to |
|---|---|---|---|
| Conversation | `Conversation` with a title and messages; an assistant message keeps its action log | independent threads, at most 100 per user; the client names the one a message goes to, none starts a new one and an empty one is reused on create; the first saved message titles it, the person may rename it; `Awaiting` stays empty since 2026-12-17 (the model reads the history instead); deleting it deletes messages and pending actions; deleted after 90 days untouched | user |
| Pending action | `PendingAction` | kind `delete_cards` or `delete_deck`; settled once, by its owner, by approve or cancel; expires after `ActionTTL` (ten minutes) | user, conversation, deck, cards |
| Report | `Report` | kind `ui_bug`, `edge_case`, `failed_task`, `feedback`; status `new`, `seen`, `fixed`, `wontfix` | user, conversation |
| AI usage | `usage.Call` rows and `DayUsage` | every model call is priced from its tokens in micro-dollars; the day's sum is compared with the plan budget | user |

Values: `Classification` (route scores, tone, social, injection, severity), route hint, `GateVerdict`, `CallVerdict`, `Decision`,
`Thresholds`, budget `Status` (percent, exhausted, resets at).

## Policies

- Gate first: text that reaches a generative model or starts an action is checked by Jev for
  prompt injection; writes and replies pass Jev gates ([ADR-0022](../decisions/ADR-0022-jev-first-gate.md)).
- The model leads: every message but injection goes to Claude Haiku (Sonnet when the person is unhappy with the last answer) with the history, action
  logs and a Jev route hint; it does deck work through the cards port and files reports itself
  ([ADR-0035](../decisions/ADR-0035-sonnet-leads-the-chat.md)).
- Destructive intents never run directly: they become a pending action.
- Budget: checked before a request, charged after every call; people see only the percent
  ([ADR-0023](../decisions/ADR-0023-ai-budget-in-model-cost.md)). The plan budget comes from billing,
  with the configured default as fallback (`assistant.go`, `plans{lookup, fallback}`).
- Agents never write to an AI-locked deck; cards enforces it in the port.

## Events

| event | direction | mechanism |
|---|---|---|
| report filed | raised | `Notifier` port |
| model call priced | raised inside | `ai_calls` row |
| account deleted | handled | `DeleteUserData` removes conversations, reports, pending actions, `ai_calls` |

## Communication

- In: REST `/api/assistant/chat` (with SSE progress), `/mcp` for agents authenticated by users,
  public `/skill/*`, admin port.
- Out: cards deck operations (`internal/mneme/agent.go::agentDecks`), billing budget, Jev, Claude
  and Gemini through `kit/ai`.
