---
id: adr-0012-mcp-agents-and-ai-lock
type: adr
title: MCP for agents with OAuth, tokens and an AI lock
summary: Agents edit decks through an MCP server in assistant; users is an OAuth 2.1 server and issues personal tokens; a per-deck AI lock blocks agent writes and only people set it.
tags: [decision, ai, mcp, security]
related: [assistant-group, users-group, adr-0013-editor-assistant-proposes-only]
sources: [internal/assistant/README.md, internal/users/README.md, internal/assistant/deckops/deckops.go, internal/mneme/agent.go]
status: active
confidence: verified
last_verified: 2026-11-30@cdea5ca
decision: accepted
---
# ADR-0012: MCP for agents with OAuth, tokens and an AI lock

Date: 2026-11-17 · Decision: accepted · Deciders: project owner

## Decision
- assistant serves `/mcp` (Streamable HTTP, stateless) and public `/skill/*` (SKILL.md, schema, examples, zip).
- users: OAuth 2.1 (RFC 8414, 9728, 7591, PKCE S256, rotating refresh, RFC 7009) for claude.ai and ChatGPT
  connectors, plus personal tokens; scopes read or write, the user can only narrow them.
- cards `AgentService` refuses changes to `ai_locked` decks with `FAILED_PRECONDITION`; the lock is
  off by default and cannot be changed through MCP.

## Consequences
- Web connectors need a public HTTPS origin; locally use Claude Code or a personal token.
- SKILL.md and schema are embedded static files: update them whenever the deck format or plugins change.
