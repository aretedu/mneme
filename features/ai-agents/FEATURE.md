# AI agents

Users connect Claude, ChatGPT, Cursor or any MCP client to their decks. The
agent reads decks and, with write access, creates, edits and deletes cards and
decks through an MCP server. Access goes through OAuth (one-click connectors)
or personal tokens. A deck owner can lock any deck against AI changes.
SKILL.md teaches any chat assistant the deck format, even without MCP.

## Scope

- MCP server at `/mcp` (Streamable HTTP) with deck tools
- OAuth 2.1 authorization server for MCP clients, consent page, personal
  access tokens, the "ШІ-агенти" page
- the "Не змінюється ШІ" deck lock enforced on every agent write
- SKILL.md, JSON Schema and examples served publicly

Not here: the Gemini assistant inside the editor
([editor-assistant](../editor-assistant/FEATURE.md)), the document format
([deck-document](../deck-document/FEATURE.md)).

## Status

Shipped 2026-11-17. Tested with a real MCP client over the gateway, OAuth
end to end, read-only tokens and locked decks.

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
