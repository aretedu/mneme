# End-to-end flow

## Connect a client with OAuth

1. The client calls `POST /mcp` without a token → gateway `forward_auth` to
   users `/auth/agent` → 401 with
   `WWW-Authenticate: Bearer resource_metadata="<origin>/.well-known/oauth-protected-resource"`.
2. The client reads protected-resource and authorization-server metadata, then
   registers itself: `POST /oauth/register` (public client, redirect URIs).
3. It opens `GET /oauth/authorize` with PKCE S256, state, scope, resource.
   users validates client and redirect, stores a request (10 minutes) and
   redirects to `/connect/<request>`.
4. The web app (signed in, or after Google sign-in returning to the same path)
   shows `ConnectPage`: client name, return host, read or read and write.
   `POST /api/users/connect/{id} {approve, scope}` → a single-use code
   (2 minutes) and the redirect URL with `code`, `state`, `iss`.
5. The client exchanges the code at `POST /oauth/token` (PKCE verifier,
   matching redirect) → access token (1 h) and refresh token (30 days, rotates).

## Call a tool

1. `POST /mcp` with `Authorization: Bearer …` → gateway strips client
   `X-Agent-*` headers, `/auth/agent` verifies the hash and returns
   `X-User-ID`, `X-Agent-Scope`, `X-Agent-Token`.
2. assistant `tools` picks the read or write MCP server by scope; read-only
   connections do not even see write tools.
3. A tool calls `deckops.Cards` (`internal/mneme/agent.go::agentDecks` over the cards group).
   Writes first check the deck's `ai_locked` (a `Locked` refusal), then go through transfer
   (import, plan, apply) or decks (delete).
4. Tool errors the agent can fix (not found, locked, format problems, stale
   version) come back as tool errors with the reason.

## Personal token

"ШІ-агенти" → name + scope → `POST /api/users/agent-tokens` → the secret is
shown once; agents send it as a bearer token.
