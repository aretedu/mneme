# Auth

People sign in to mneme with their Google account. The users service keeps the
account (display name, avatar, linked identities) and a server-side session;
the gateway checks the session on every API call and passes the user id to the
other services. Deleting the account deletes the user's data in every service.

## Scope

- Google sign-in (OpenID Connect, authorization code with PKCE), sessions,
  sign-out, `/auth/status` for the web app
- accounts: profile, rename, delete with cascading deletion across services
- the gateway check (`forward_auth` to `/auth/session`) used by every `/api/*`
  route

Not here: agent tokens and the OAuth server for MCP clients
([ai-agents](../ai-agents/FEATURE.md)).

## Status

Shipped. Google is the only provider; a mock OIDC server stands in for Google
locally.

## Read next

[business-context](business-context.md) →
[end-to-end-flow](end-to-end-flow.md) →
[per-app-responsibility](per-app-responsibility.md) →
[backend-structure](backend-structure.md) →
[frontend-structure](frontend-structure.md) →
[data-model](data-model.md) →
[integration-points](integration-points.md) →
[known-gotchas](known-gotchas.md) →
[entry-points.json](entry-points.json)
