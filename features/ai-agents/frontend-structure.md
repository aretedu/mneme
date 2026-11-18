# Frontend structure

- Routes `/agents`, `/connect/<request>`, `/connect?error=`.
- `AgentsPage.tsx`: MCP URL with copy, how to add it to Claude and Claude Code,
  skill download and SKILL.md link, connected apps, personal tokens (secret
  shown once), revoke with confirmation.
- `ConnectPage.tsx`: request details, scope choice (write disabled when the
  client asked only for read), approve or deny, then
  `window.location.assign(redirect)`.
- Account menu item "ШІ-агенти" and a home panel link to the page.
- `api.connect`, `api.agentTokens` in `web/src/lib/api.ts`.
