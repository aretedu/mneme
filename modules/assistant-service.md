---
id: assistant-service
type: module
title: assistant service
summary: MCP server for agents (stateless Streamable HTTP over cards AgentService), public SKILL.md with schema and examples, and the Gemini assistant of the JSON editor.
tags: [module, assistant, mcp, gemini]
related: [adr-0012-mcp-agents-and-ai-lock, adr-0013-editor-assistant-proposes-only, deck-format-four-places]
sources: [assistant/README.md, assistant/internal/tools, assistant/internal/skill/files/SKILL.md, assistant/internal/editor]
status: active
confidence: verified
last_verified: 2026-11-30@cdea5ca
---
# assistant service

Responsibility: AI around decks. Modules `skill` (embedded static files), `tools` (MCP), `editor`
(Gemini). No database. Tools, routes, limits: `assistant/README.md`; docs `ai-agents`, `editor-assistant`.

## Invariants
- Read-only connections get a server without write tools; scope comes from `X-Agent-Scope` set by the gateway.
- All deck changes go through cards `AgentService`, which enforces the AI lock and document versions.
- `update_cards`/`delete_cards` read, patch and apply with the version, retrying once on a concurrent change.
- Errors the agent can fix (not found, locked, per-card format problems, stale version) are tool errors with a reason; others are logged and generic.
- `SKILL.md`, `schema.json` and examples are embedded: they must change with the deck format or plugins.
- Editor: whole document in, whole document out; web shows a diff, the person applies.

## Status
MCP via go-sdk, stateless (no sampling). Editor limits are in memory per instance. Voice removed from the skill on 2026-11-29.
