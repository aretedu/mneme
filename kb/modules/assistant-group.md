---
id: assistant-group
type: module
title: assistant group
summary: MCP server for agents over the cards deck port, public SKILL.md and the assistant chat (Claude-led deck work and reports behind Jev gates).
tags: [module, assistant, mcp, jev, claude]
related: [adr-0027-admin-console-and-role, adr-0028-audit-events-in-kit, adr-0012-mcp-agents-and-ai-lock, adr-0024-remove-editor-assistant, adr-0020-assistant-chat-triage, adr-0035-sonnet-leads-the-chat, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, ai-library, deck-format-four-places, account-deletion-flow]
sources: [internal/assistant/README.md, internal/assistant/tools, internal/assistant/skill/files/SKILL.md, internal/assistant/concierge, internal/assistant/deckops/deckops.go, internal/assistant/usage]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
---
# assistant group

Responsibility: AI around decks. Modules `skill` (embedded static files), `tools` (MCP), `concierge` (assistant chat, schema `assistant`), `usage` (daily AI budget in model cost,
table `ai_usage`, a daily total for everyone in `ai_totals`, and every model call with its tokens, model and feature in `ai_calls`, kept `MNEME_USAGE_KEEP_CALLS`, 90 days); shared package `deckops` for deck
operations used by `tools` and `concierge`. Model clients come from [ai-library](ai-library.md).
Tools, routes, limits, config: `internal/assistant/README.md`; features [ai-agents](../features/ai-agents.md), [assistant-chat](../features/assistant-chat.md). The editor assistant was removed on 2026-12-07
([ADR-0024](../decisions/ADR-0024-remove-editor-assistant.md)).

## Invariants
- Read-only connections get a server without write tools; scope comes from `X-Agent-Scope` set by the gateway.
- All deck changes go through `deckops.Cards`, implemented by `internal/mneme/agent.go::agentDecks`
  over the cards group; it enforces the AI lock and document versions. `actor.go` marks every call
  with the agent actor (`assistant` unless an MCP token is already the actor).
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
- Chat data, AI usage rows and the group's audit events are deleted by `assistant.Group.DeleteUserData` on account deletion.
- Every Jev and Claude client is wrapped by the `usage` meter, and the chat calls
  `Begin` before work; a model client added without the meter is free for people
  ([ADR-0023](../decisions/ADR-0023-ai-budget-in-model-cost.md), `usage/usecase/service_test.go`).
- A refusal with `Locked` means the AI lock, `Stale` a changed version (`internal/mneme/agent.go::agentError`).
- Chat: Jev runs before Claude on every message ([ADR-0022](../decisions/ADR-0022-jev-first-gate.md));
  flagged injection never reaches Claude; everything else goes to Haiku, or Sonnet for an unhappy person, with a route hint
  ([ADR-0035](../decisions/ADR-0035-sonnet-leads-the-chat.md)); a text «так» settles a deletion
  only above `CONFIRM_MIN`, with «approve» listed last (`classifier.confirmQuestion`).
- Chat replies Claude writes pass a seven-question Jev gate against tool facts and evidence; any
  failure, a Jev error or an over-long text shows the template instead (`usecase/gate.go`,
  `classifier/gate.go`, eval `testdata/gate.jsonl`).
- Chat writes carry only links the user typed, pass a Jev call gate (follows, overreach, foreign;
  deletions only foreign, refining a deck made in the same run skips it), at most eight reads,
  six writes and six lookups; deck data and lookup results reach Claude between per-run markers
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
the chat does the same deck work without JSON. Rework on 2026-12-17: Sonnet reads every message,
Jev only gates and hints, action logs, Wikipedia lookup, prompt caching, budgets raised.
