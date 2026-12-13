# Known gotchas

- Web connectors such as claude.ai need a public HTTPS origin; on localhost
  use Claude Code or a personal token.
- `MNEME_PUBLIC_ORIGIN` of users and assistant must match the address clients
  use: it is the OAuth issuer, the resource `<origin>/mcp` and the URL inside
  SKILL.md.
- Redirect URIs: https, http only for loopback (any port), private schemes like
  `cursor://`; `javascript:`, `data:`, `file:` are refused.
- The lock is checked when a write starts; `update_cards` and `delete_cards`
  read, patch and apply with the version and retry once on a concurrent change.
- The MCP server is stateless (no sessions), so server-to-client requests such
  as sampling are not available.
- Rate limits live in the memory of each users instance; stale clients are
  removed when another client registers, not on a schedule.
