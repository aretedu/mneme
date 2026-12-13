# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | consent page, agents page, token creation and revocation, AI lock switch | handle OAuth codes or tokens |
| gateway | public OAuth routes, `/mcp` behind `/auth/agent`, strips `X-Agent-*` | let `/auth/agent` be called from outside |
| users `agents` | clients, requests, codes, tokens, verification, consent decisions | know about decks |
| assistant `tools` | MCP protocol, tools, read/write servers, read-modify-write with retries | write to cards without the version or the lock check |
| assistant `skill` | public guide, schema, examples, zip | — |
| cards | the agent deck port (in `internal/mneme`), lock enforcement, all validation | trust the agent's document |
