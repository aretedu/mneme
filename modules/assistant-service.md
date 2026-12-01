---
id: assistant-service
type: module
title: assistant service
summary: MCP server for agents over cards AgentService, public SKILL.md, the Gemini assistant of the JSON editor and the assistant chat (Jev triage, Claude deck work, reports).
tags: [module, assistant, mcp, gemini, jev, claude]
related: [adr-0012-mcp-agents-and-ai-lock, adr-0013-editor-assistant-proposes-only, adr-0020-assistant-chat-triage, ai-library, deck-format-four-places, account-deletion-flow]
sources: [assistant/README.md, assistant/internal/tools, assistant/internal/skill/files/SKILL.md, assistant/internal/editor, assistant/internal/concierge, assistant/internal/deckops/deckops.go]
status: active
confidence: verified
last_verified: 2026-12-01@cdea5ca
---
# assistant service

Responsibility: AI around decks. Modules `skill` (embedded static files), `tools` (MCP), `editor`
(Gemini), `concierge` (assistant chat, database `assistant`); shared package `deckops` for deck
operations used by `tools` and `concierge`. Model clients come from [ai-library](ai-library.md).
Tools, routes, limits, config: `assistant/README.md`; docs `ai-agents`, `editor-assistant`,
`assistant-chat`.

## Invariants
- Read-only connections get a server without write tools; scope comes from `X-Agent-Scope` set by the gateway.
- All deck changes go through cards `AgentService`, which enforces the AI lock and document versions.
- `update_cards`/`delete_cards` read, patch and apply with the version, retrying once on a concurrent change.
- Errors the agent can fix (not found, locked, per-card format problems, stale version) are tool errors with a reason; others are logged and generic.
- `SKILL.md`, `schema.json` and examples are embedded: they must change with the deck format or plugins.
- Editor: whole document in, whole document out; web shows a diff, the person applies.
- Chat: tone never sets the route; a real complaint must not end as noise (policy tests in
  `concierge/domain/policy_test.go`, eval `task eval`).
- Chat deletions are pending actions confirmed by the user; the agent tool never deletes directly
  (`concierge/adapter/out/agent/agent_test.go`).
- Chat data is deleted by `mneme.assistant.v1.UserDataService/DeleteUserData` on account deletion.
- `FailedPrecondition` from cards means the AI lock (`deckops/cards/client.go`).

## Status
MCP via go-sdk, stateless (no sampling). Editor limits are in memory per instance. Voice removed from the skill on 2026-11-29.
Chat built 2026-12-01 ([ADR-0020](../decisions/ADR-0020-assistant-chat-triage.md)); off without
`MNEME_JEV_API_KEY`; not yet evaluated against the real Jev.
