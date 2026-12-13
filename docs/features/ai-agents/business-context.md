# Business context

- People already work in AI chats; letting the chat manage decks removes copy
  and paste. Agents may delete for convenience, but agents make mistakes, so
  owners can lock important decks: locked decks are readable, every change is
  refused. Only a person can toggle the lock, never an agent.
- Two ways in: OAuth for clients that support MCP authorization (claude.ai,
  ChatGPT connectors, Claude desktop and Code) and personal tokens for agents
  that take a static bearer token.
- Scopes are coarse on purpose: read (`decks:read`) or read and write
  (`decks:write`). On the consent page the user can narrow what the client
  asked for, never widen it.
- Tokens are revocable from the "ШІ-агенти" page; personal tokens do not
  expire, OAuth access tokens live an hour and refresh tokens rotate.
- SKILL.md is public so any chat can produce importable decks without an
  account connection.
