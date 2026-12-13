---
id: deck-document
type: feature
title: Deck document (mneme-deck JSON)
summary: One JSON format for import, export, the JSON editor with plan and apply under If-Match, and AI agents; photos travel as library ids or https links; input is hostile.
tags: [feature, transfer, json, import, export]
related: [cards-context, cards-transfer, adr-0010-json-only-deck-format, deck-format-four-places, hostile-input, optimistic-concurrency, cards-and-plugins, ai-agents, library]
sources: [internal/cards/transfer/module.go, internal/cards/transfer/adapter/in/rest/handler.go::Routes, internal/cards/transfer/usecase/service.go::Import, internal/cards/transfer/usecase/document.go, internal/cards/transfer/format/edit.go, internal/cards/transfer_bridge.go::transferImages, kit/fetch/fetch.go, internal/assistant/skill/files/schema.json, web/src/components/ImportDialog.tsx, web/src/components/DocumentEditor.tsx, web/src/components/CodeEditor.tsx, web/src/lib/deckSchema.ts::validateDeck, web/src/lib/jsonLocate.ts::locate, web/src/components/DeckTools.tsx::FilesPanel]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Deck document (mneme-deck JSON)

A whole deck as one JSON document (`mneme-deck`, version 1): the only import and export format, the
text the JSON editor edits, the input agents write and what SKILL.md teaches. Deck work through the
chat is in [assistant-chat](assistant-chat.md), MCP in [ai-agents](ai-agents.md). Status: shipped;
CSV, TSV, YAML and ZIP removed 2026-11-17; the editor has no AI assistant since 2026-12-07.

## Rules

- One format is easier to document, validate and teach to AI than five, and keeps rich sides.
- People create decks with ChatGPT or Claude and paste them; import needs no empty deck first.
- Photos travel as references: a library file id (round trip inside one account) or a public https
  link that mneme downloads into the library. Files are never embedded.
- Input is hostile: size limits, unknown fields rejected, SSRF-safe downloads, images re-encoded
  ([hostile-input](../patterns/hostile-input.md)).
- Editing a whole deck can delete cards, so the editor always shows a plan first and sends the
  version it started from ([optimistic-concurrency](../patterns/optimistic-concurrency.md)).

Shape: `{"format":"mneme-deck","version":1,"deck":{"name","description"},"cards":[...]}`; a side is
`question` (plain) or `front` (blocks), likewise `answer` or `back`; `id` only in the editor;
`image` is a library id or an https link. The version is the first 16 bytes of SHA-256 of the
rendered document, sent as `ETag`, expected in `If-Match`. Agents' JSON Schema:
`internal/assistant/skill/files/schema.json`.

## Flows

Import a new deck:
1. Deck browser → «імпорт» → `ImportDialog`: a `.json` file or pasted text, validated live by `deckSchema.ts`.
2. `POST /api/decks/import?folderId=&name=` → transfer `Import`: `ParseJSON` (unknown fields
   rejected) → `Validate` (import mode: name optional, ≥1 card, ids ignored, image refs parsed).
3. Each distinct image is resolved once: library ids through the drive client, links through
   `kit/fetch` (https only, private addresses refused at dial time), normalized like an upload.
   Problems are collected per card into one 422.
4. Decks `Create` (+ move into the folder), cards `CreateMany` with photos; if cards fail, the new
   deck is deleted. The web app opens `/deck/<id>`.

Edit in the JSON editor:
1. Deck settings → json → `GET /api/decks/{id}/document` (body and `ETag`, cards with ids).
2. «переглянути зміни» → `POST /api/decks/{id}/document/plan` with `If-Match` → renamed, created,
   updated, deleted (with questions), photos added and removed, unchanged. No downloads at plan time.
3. «застосувати» → `PUT /api/decks/{id}/document` with `If-Match` → the diff is applied in one
   transaction (photos stored first and dropped again on failure); new document and version return.
4. A stale version is 412; the user keeps their edits or reloads.

Export: `GET /api/decks/{id}/export` → `<deck-name>.json` without card ids, photos as library ids.

## Entry points

- `internal/cards/transfer/usecase/service.go::Import` (import, export, images) and
  `usecase/document.go` (versioning, plan, apply); validation in `transfer/format/edit.go`.
- `internal/cards/transfer_bridge.go::transferImages`: library files and safe link downloads; `kit/fetch/fetch.go`.
- Web: `ImportDialog.tsx`, `DocumentEditor.tsx`, `CodeEditor.tsx` (CodeMirror in a shadow root),
  `lib/deckSchema.ts::validateDeck`, `lib/jsonLocate.ts::locate`, `DeckTools.tsx::FilesPanel`.

## Integration

| with | how |
|---|---|
| decks-and-folders | `Create`, `Move`, `Update`, `Delete` on rollback |
| cards-and-plugins | `CreateMany`, `ApplyDeck`; sides validated by `content` and plugins |
| library | photos through the drive client; quota errors become 507 |
| ai-agents | the deck port (`internal/mneme/agent.go`) exposes `Import`, `GetDocument`, `Apply` |

## Gotchas

- Card ids are ignored on import but keep cards in the editor: a card whose id is missing from an
  edited document is deleted with its review progress.
- Library ids work only in the account that owns the file; a document given to someone else loses
  its photos unless ids are replaced by links.
- Many image hosts (Wikimedia, for example) refuse generic user agents; the error comes back per
  card as "the link could not be downloaded: status 4xx".
- Links are downloaded on apply, not on plan, so a plan can pass and the apply fail on a dead link.
- A format change must update four places together ([deck-format-four-places](../gotchas/deck-format-four-places.md)).
