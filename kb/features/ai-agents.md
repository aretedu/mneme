---
id: ai-agents
type: feature
title: AI agents (MCP, OAuth, personal tokens, AI lock)
summary: People connect Claude, ChatGPT, Cursor or any MCP client to their decks through OAuth or personal tokens; read or write scope; the AI lock refuses every agent write; SKILL.md is public.
tags: [feature, ai, mcp, oauth, agents]
related: [assistant-context, users-context, assistant-group, users-group, adr-0012-mcp-agents-and-ai-lock, public-origin-must-match, deck-document, assistant-chat, decks-and-folders]
sources: [internal/users/agents/module.go, internal/users/agents/adapter/in/rest/oauth.go::Routes, internal/users/agents/adapter/in/rest/handler.go::Routes, internal/users/agents/usecase/service.go, internal/users/agents/domain/domain.go::ValidateRedirectURI, internal/assistant/tools/server.go, internal/assistant/actor.go, internal/assistant/skill/skill.go, internal/assistant/skill/files/SKILL.md, internal/mneme/agent.go::agentDecks, infra/gateway/Caddyfile, web/src/components/AgentsPage.tsx, web/src/components/ConnectPage.tsx]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# AI agents (MCP, OAuth, personal tokens, AI lock)

People connect an AI client to their decks: the agent reads decks and, with write access, creates,
edits, splits and deletes cards and decks through the MCP server at `/mcp` (Streamable HTTP). Access is
OAuth (one-click connectors) or a personal token. SKILL.md teaches any chat the deck format, even
without MCP. The chat is in [assistant-chat](assistant-chat.md), the format in [deck-document](deck-document.md).
Status: shipped 2026-11-17; tested with a real MCP client over the gateway, OAuth end to end,
read-only tokens and locked decks.

## Rules

- Agents may delete for convenience, but agents make mistakes: a locked deck («Не змінюється ШІ») is
  readable and every change is refused. Only a person toggles the lock.
- OAuth for clients that support MCP authorization (claude.ai, ChatGPT connectors, Claude desktop and
  Code); personal tokens for agents that take a static bearer token.
- Scopes are coarse: `decks:read` or `decks:write`; on the consent page the user can narrow what the
  client asked for, never widen it.
- Tokens are revocable on the «ШІ» page; personal tokens do not expire, OAuth access tokens live an
  hour, refresh tokens 30 days and rotate. Only hashes are stored.
- SKILL.md, the JSON Schema and examples are public, so any chat can produce importable decks.
- Redirect URIs: https; http only for loopback (any port); private schemes like `cursor://`;
  `javascript:`, `data:`, `file:` refused (`domain.go::ValidateRedirectURI`); at most 10 per client.

## Flows

Connect with OAuth:
1. `POST /mcp` without a token → gateway `forward_auth` to `/auth/agent` → 401 with
   `WWW-Authenticate: Bearer resource_metadata="<origin>/.well-known/oauth-protected-resource"`.
2. The client reads the metadata and registers: `POST /oauth/register` (public client, redirect URIs).
3. `GET /oauth/authorize` with PKCE S256, state, scope, resource → users stores a request
   (10 minutes) and redirects to `/connect/<request>`.
4. `ConnectPage` (after Google sign-in if needed) shows the client, return host and scope →
   `POST /api/users/connect/{id} {approve, scope}` → a single-use code (2 minutes) and the redirect
   with `code`, `state`, `iss`.
5. `POST /oauth/token` with the PKCE verifier → access and refresh tokens.

Call a tool:
1. `POST /mcp` with a bearer token → the gateway strips client `X-Agent-*`; `/auth/agent` verifies
   the hash and returns `X-User-ID`, `X-Agent-Scope`, `X-Agent-Token`.
2. assistant `tools` picks the read or write MCP server by scope; read-only connections do not see
   write tools.
3. A tool calls `deckops` over `internal/mneme/agent.go::agentDecks`: writes first check `ai_locked`
   (`deckops.RefusalError{Locked: true}`), then go through transfer (import, plan, apply) or decks (delete).
4. Errors the agent can fix (not found, locked, format, stale version) return as tool errors with the reason.

Personal token: «ШІ» page → name and scope → `POST /api/users/agent-tokens` → the secret is shown once.

## Entry points

- `internal/users/agents/adapter/in/rest/oauth.go::Routes` (metadata, register, authorize, token,
  revoke, `/auth/agent`) and `handler.go::Routes` (consent, personal tokens); `usecase/service.go`
  (flows, PKCE, rotation, verification).
- `internal/assistant/tools/server.go` (MCP server and tools), `internal/assistant/actor.go`
  (deck calls marked with the assistant actor), `internal/assistant/skill/` (SKILL.md, schema, examples, zip).
- `internal/mneme/agent.go::agentDecks`; Caddy snippet `(agent)` with `copy_headers X-User-ID X-Agent-Scope X-Agent-Token`.
- Web: `AgentsPage.tsx` (MCP address, instructions, skill download, tokens), `ConnectPage.tsx`.

## Integration

| with | how |
|---|---|
| auth | consent needs a session; agent tokens go with the account |
| decks-and-folders | `ai_locked`, deck list with folder paths |
| deck-document | every agent write is an import or a document apply with a version |
| assistant-chat | shares `deckops` and SKILL.md |

## Gotchas

- Web connectors such as claude.ai need a public HTTPS origin; on localhost use Claude Code or a
  personal token.
- `MNEME_PUBLIC_ORIGIN` is the OAuth issuer, the resource `<origin>/mcp` and the URL in SKILL.md
  ([public-origin-must-match](../gotchas/public-origin-must-match.md)).
- The lock is checked when a write starts; `update_cards` and `delete_cards` read, patch and apply
  with the version and retry once on a concurrent change.
- The MCP server is stateless, so server-to-client requests such as sampling are not available.
- Rate limits live in process memory; stale OAuth clients (no requests, codes or tokens for a week)
  are removed when another client registers, not on a schedule.
