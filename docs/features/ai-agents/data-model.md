# Data model

Database `users`, module `agents`.

- `oauth_clients(id 'mcp_…', name, redirect_uris text[1..10], created_at)`;
  clients without requests, codes or tokens are removed after a week
- `oauth_requests(id, client_id, redirect_uri, state, code_challenge, scope
  read|write, created_at, expires_at)`
- `oauth_codes(code_hash pk, client_id, user_id, redirect_uri, code_challenge,
  scope, expires_at)`; deleted on use
- `agent_tokens(id, user_id, kind personal|oauth, name, client_id (oauth only),
  scope, prefix, access_hash unique, access_expires_at, refresh_hash unique,
  refresh_expires_at, created_at, last_used_at)`

`decks.ai_locked` in `cards` is the lock.
