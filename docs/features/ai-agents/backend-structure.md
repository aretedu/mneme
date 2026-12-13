# Backend structure

## users `agents`

| endpoint | access |
| --- | --- |
| `GET /.well-known/oauth-authorization-server`, `GET /.well-known/oauth-protected-resource[/mcp]` | public, CORS |
| `POST /oauth/register`, `POST /oauth/token`, `POST /oauth/revoke` | public, CORS, 30 per minute per address |
| `GET /oauth/authorize` | public, redirects to `/connect/<id>` |
| `GET /auth/agent` | gateway only |
| `GET/POST /api/users/connect/{id}` | session |
| `GET/POST /api/users/agent-tokens`, `DELETE /api/users/agent-tokens/{id}` | session |

Secrets: 130-bit random with prefixes `mneme_pat_`, `mneme_at_`, `mneme_rt_`,
`mneme_ac_`; only SHA-256 stored. Config `MNEME_AGENTS_*`.

## assistant `tools`

Stateless Streamable HTTP with JSON responses; tools `list_decks`, `get_deck`,
`get_deck_format` (read) and `create_deck`, `add_cards`, `update_cards`,
`delete_cards`, `update_deck` (with `dry_run`), `delete_deck` (write);
resources `mneme://skill/SKILL.md`, `mneme://skill/schema.json`.

## Deck port `deckops.Cards`

`ListDecks`, `GetDocument`, `Import`, `Apply` (`dryRun`), `DeleteDeck`, implemented
by `internal/mneme/agent.go::agentDecks` over the cards group. Not found, a locked
deck (`RefusalError.Locked`), format problems and a stale version
(`RefusalError.Stale`) come back as refusals with a message the agent can act on;
anything else is logged and generic.
