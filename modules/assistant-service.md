---
id: assistant-service
type: module
title: assistant service
summary: MCP server for agents over cards AgentService, public SKILL.md and the assistant chat (Jev triage, Claude deck work, reports).
tags: [module, assistant, mcp, jev, claude]
related: [adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, adr-0012-mcp-agents-and-ai-lock, adr-0024-remove-editor-assistant, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, ai-library, deck-format-four-places, account-deletion-flow]
sources: [assistant/README.md, assistant/internal/tools, assistant/internal/skill/files/SKILL.md, assistant/internal/concierge, assistant/internal/deckops/deckops.go, assistant/internal/usage]
status: active
confidence: verified
last_verified: 2026-12-06@02209ee
---
# assistant service

Responsibility: AI around decks. Modules `skill` (embedded static files), `tools` (MCP), `concierge` (assistant chat, database `assistant`), `usage` (daily AI budget in model cost,
table `ai_usage`, and every model call with its tokens, model and feature in `ai_calls`, kept `MNEME_USAGE_KEEP_CALLS`, 90 days); shared package `deckops` for deck
operations used by `tools` and `concierge`. Model clients come from [ai-library](ai-library.md).
Tools, routes, limits, config: `assistant/README.md`; docs `ai-agents`, `assistant-chat`. The editor assistant was removed on 2026-12-07
([ADR-0024](../decisions/ADR-0024-remove-editor-assistant.md)).

## Invariants
- Read-only connections get a server without write tools; scope comes from `X-Agent-Scope` set by the gateway.
- All deck changes go through cards `AgentService`, which enforces the AI lock and document versions.
- `update_cards`/`delete_cards` read, patch and apply with the version, retrying once on a concurrent change.
- Errors the agent can fix (not found, locked, per-card format problems, stale version) are tool errors with a reason; others are logged and generic.
- `SKILL.md`, `schema.json` and examples are embedded: they must change with the deck format or plugins.
- Chat: tone never sets the route; a real complaint must not end as noise (policy tests in
  `concierge/domain/policy_test.go`, eval `task eval`).
- Chat deletions are pending actions confirmed by the user; the agent tool never deletes directly
  (`concierge/adapter/out/agent/agent_test.go`).
- Reports are visible to `X-User-Role: admin`; the env list of developer ids is gone (2026-12-13).
- MCP tool calls are recorded as `mcp_tool_called` with the agent token id as actor
  (`X-Agent-Token` from the gateway; `tools/server_test.go::TestToolCallsAreAuditedAsTheToken`).
- Chat data and AI usage rows are deleted by `mneme.assistant.v1.UserDataService/DeleteUserData` on account deletion.
- Every Jev and Claude client is wrapped by the `usage` meter, and the chat calls
  `Begin` before work; a model client added without the meter is free for people
  ([ADR-0023](../decisions/ADR-0023-ai-budget-in-model-cost.md), `usage/usecase/service_test.go`).
- `FailedPrecondition` from cards means the AI lock (`deckops/cards/client.go`).
- Chat: Jev runs before Claude on every message ([ADR-0022](../decisions/ADR-0022-jev-first-gate.md));
  flagged injection never reaches Claude; a confident Jev intent narrows Claude's tools
  (`agent.ToolsFor`); a text «так» settles a deletion only above `CONFIRM_MIN`, with «approve»
  listed last (`classifier.confirmQuestion`).
- Chat replies Claude writes pass a six-question Jev gate against tool facts and evidence; any
  failure, a Jev error or an over-long text shows the template instead (`usecase/gate.go`,
  `classifier/gate.go`, eval `testdata/gate.jsonl`).
- Chat writes carry only links the user typed, pass a Jev call gate (follows, overreach, foreign)
  and a budget of six reads and three writes; deck data reaches Claude between per-run markers
  (`agent/links.go`, `agent/agent.go`, `testdata/calls.jsonl`, `agent/obedient_test.go`).

## Status
MCP via go-sdk, stateless (no sampling). The daily AI budget is in Postgres. Voice removed from the skill on 2026-11-29.
Chat built 2026-12-01 ([ADR-0020](../decisions/ADR-0020-assistant-chat-triage.md)); off without
`MNEME_JEV_API_KEY`. Jev-first round 2026-12-06: small talk, feedback, injection gate, severity,
text confirmations, intent/deck resolution, help catalog (`concierge/help`), duplicates; checked
live, full `task eval` with the real key still pending. Livelier chat the same day: 178 reply
variants without repeats in a conversation, time-of-day and `.again` greetings, Claude-written
replies behind the Jev gate, suggestion chips. Injection defence round the same night: four-question
input battery, invisible-character guard, call gate, link block, spotlighting, run caps, editor
diff flags new links. Then: 16k output tokens with decks in parts, Jev-decided retry on Sonnet,
ask modes, deck links, SSE progress with stop. Phase 4 the same day: editor on Claude Haiku
through `claude.Generate` (Gemini fallback), Jev gate on every editor message and a leak check
on the reply, invisible-character guard and new-link notes; `internal/textguard` shared with the
chat. Haiku needs `document` in the schema's required list, else it sometimes drops it. First full live eval passed after rewording
the gates; `task eval` reads the Jev key from `infra/.env`. Editor assistant removed on 2026-12-07:
the chat does the same deck work without JSON.
