# Deck document

A whole deck as one JSON document (`mneme-deck`, version 1). It is the only
import and export format, the text that the JSON editor edits, the input AI
agents write, and what SKILL.md teaches chat assistants to produce.

## Scope

- import a document as a new deck (in the current folder) or into a deck
- export a deck
- the JSON editor in deck settings: CodeMirror, live validation, formatting,
  plan and apply with optimistic versioning
- photos by library file id or public https link

Not here: deck work through the assistant chat
([assistant-chat](../assistant-chat/FEATURE.md)), MCP tools
([ai-agents](../ai-agents/FEATURE.md)). The editor has no AI assistant since
2026-12-07.

## Status

Shipped. CSV, TSV, YAML and ZIP were removed on 2026-11-17; JSON is the only
format.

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
