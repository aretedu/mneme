---
id: assistant-context
type: architecture
title: Assistant bounded context
summary: DDD canvas of assistant (core AI deck work, supporting support): aggregates Conversation, PendingAction, Report, AI usage; Jev gate and triage as domain policies; MCP and SKILL.md as open host.
tags: [architecture, ddd, assistant, ai, aggregates]
related: [context-map, glossary, assistant-group, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, adr-0012-mcp-agents-and-ai-lock, jev-first-option-bias]
sources: [internal/assistant/concierge/domain/domain.go, internal/assistant/concierge/domain/policy.go, internal/assistant/concierge/usecase/ports.go, internal/assistant/concierge/usecase/service.go, internal/assistant/usage/domain/domain.go, internal/assistant/assistant.go, internal/assistant/skill, internal/assistant/tools]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Assistant bounded context

Purpose: let people and agents change decks in plain words, and route problems to developers.
Subdomains: AI deck work (core), support (supporting). Code `internal/assistant`, schema
`assistant`. Module wiring: [assistant-group](../modules/assistant-group.md).
Features: [assistant-chat](../features/assistant-chat.md), [ai-agents](../features/ai-agents.md).

## Aggregates

| aggregate | root and parts | invariants | refers by id to |
|---|---|---|---|
| Conversation | `Conversation` with messages | `Awaiting` is empty, `clarify` (one clarifying question per chain) or `answer` (Claude asked and the next message goes back to it); the latest one younger than 24 h is reused; deleted after 90 days untouched | user |
| Pending action | `PendingAction` | kind `delete_cards` or `delete_deck`; settled once, by its owner, by approve or cancel; expires after `ActionTTL` (ten minutes) | user, conversation, deck, cards |
| Report | `Report` | kind `ui_bug`, `edge_case`, `failed_task`, `feedback`; status `new`, `seen`, `fixed`, `wontfix` | user, conversation |
| AI usage | `usage.Call` rows and `DayUsage` | every model call is priced from its tokens in micro-dollars; the day's sum is compared with the plan budget | user |

Values: `Classification` (route, intent, tone, social, scores), `GateVerdict`, `Decision`,
`Thresholds`, budget `Status` (percent, exhausted, resets at).

## Policies

- Gate first: text that reaches a generative model or starts an action is checked by Jev for
  prompt injection and intent ([ADR-0022](../decisions/ADR-0022-jev-first-gate.md)).
- Triage in plain code: the route decides; bugs and feedback become reports for developers,
  deck requests go to Claude Haiku through the cards port ([ADR-0020](../decisions/ADR-0020-assistant-chat-triage.md)).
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
