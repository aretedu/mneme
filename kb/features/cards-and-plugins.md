---
id: cards-and-plugins
type: feature
title: Cards and plugins
summary: Card sides are block documents with plugin nodes (math, code, cloze) validated server-side against manifests; per-user plugin installs; one re-encoded photo per card in the library.
tags: [feature, cards, plugins, content]
related: [cards-context, cards-content-and-plugins, adr-0011-card-sides-as-block-documents, decks-and-folders, review, deck-document, library, file-storing-group]
sources: [internal/cards/cards/module.go, internal/cards/cards/adapter/in/rest, internal/cards/cards/usecase/service.go, internal/cards/content/content.go::Normalize, internal/cards/plugins/registry.go, internal/cards/plugins/builtin/builtin.go, internal/cards/cards/adapter/out/drive/files.go, internal/cards/cards/adapter/out/processor, web/src/components/CardForm.tsx, web/src/components/SideEditor.tsx, web/src/components/PluginForm.tsx, web/src/components/DocView.tsx, web/src/components/CardsView.tsx, web/src/lib/content.ts, web/src/lib/plugins.ts]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Cards and plugins

A card has a front and a back; each side is a small document of blocks: paragraphs with inline
formulas or gaps, and blocks such as code or formulas. Plugins define the rich parts, the server
validates every plugin node against the plugin's parameter schema, the web app renders it. A card
may carry one photo. There is no speech of any kind ([ADR-0015](../decisions/ADR-0015-audio-lessons-only.md)).
Status: shipped; documents and plugins 2026-11-16.

## Rules

- Plugins are blocks with typed parameters, not HTML: the server validates them, they cannot inject
  markup, and the same document renders on any client ([ADR-0011](../decisions/ADR-0011-card-sides-as-block-documents.md)).
- The editor offers only installed plugins, but documents are validated against every available
  plugin, so a copied deck keeps working when its new owner did not install a plugin.
- Plain-text projections `title` and `content` (≤5000) are kept for search and lists.
- The math `speak` parameter stays in the manifest so older decks remain valid; nothing reads it.
- Photos are re-encoded server-side (JPEG or PNG, ≤1600 px, metadata stripped), one per card, and
  count against the library quota.
- Limits per side (`content.go`): 40 blocks, 200 nodes, 5000 characters of text, 32 KiB encoded.

## Flows

Create a card:
1. Deck page → «картка» → `CardForm` with a `SideEditor` per side; `GET /api/plugins` gives the
   installed manifests (cached in `web/src/lib/plugins.ts`); `PluginForm` builds forms from schemas.
2. `POST /api/cards {deckId, front, back}` → cards `Create` → each side through `content.Normalize`
   with the plugins `Check` → stored as jsonb with the text projections.
3. Photo: `PUT /api/cards/{id}/image` with the raw image → decode, rotate, resize, re-encode →
   drive upload → `card_images` row.

Show a card: `GET /api/cards?deckId=` → `CardsView` renders sides with `DocView`; `math` loads KaTeX
lazily, `code` highlight.js lazily, `cloze` shows a gap until revealed.

Install a plugin: registry → plugins → «додати собі» → `PUT /api/plugins/{id}/installed` →
`user_plugins` row; the editor shows it after the cache is invalidated.

## Entry points

- `internal/cards/cards/usecase/service.go`: create, update, delete, photos, `CreateMany`, `ApplyDeck`.
- `internal/cards/content/content.go::Normalize`: document model and limits.
- `internal/cards/plugins/registry.go` (manifests, checks), `plugins/builtin/builtin.go` (math, code, cloze).
- Photos: `cards/adapter/out/drive/files.go`, image normalization in `cards/adapter/out/processor`.
- Web: `CardForm.tsx`, `SideEditor.tsx`, `PluginForm.tsx`, `DocView.tsx`, `CardsView.tsx`, `lib/content.ts`.

## Integration

| with | how |
|---|---|
| library | `internal/drive/client` upload, open, copy, delete; drive asks cards to release files (`bridges.go::fileOwners`) |
| review | reads cards through `internal/cards/bridge.go::reviewCards`; card deletion forgets review state |
| registry | `CopyDeck` copies cards and photo files to the new owner |
| deck-document | `CreateMany` and `ApplyDeck` are the write paths for import and the JSON editor |
| ai-agents | agents edit cards only through the deck document |

## Gotchas

- A plugin node must carry `version`; an unknown plugin or version is rejected, not dropped.
- `title`/`content` are derived; writing only them creates one paragraph per line, so they do not
  round-trip rich content.
- KaTeX rejects `\href`, `\url`, macros and includes on the server; the client renders with
  `trust: false` as a second defence.
- A copied deck may contain a plugin the user cannot insert again until they install it.
- Each card photo is its own drive file; copying a deck duplicates bytes and quota usage.
