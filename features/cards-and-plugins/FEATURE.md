# Cards and plugins

A card has a front and a back. Each side is a small document of blocks:
paragraphs of text with inline formulas or gaps, and blocks such as code,
formulas or a voice button. Plugins define those rich parts; the server
validates every plugin node against the plugin's parameter schema, the web app
renders it. A card may carry one photo.

## Scope

- cards CRUD inside a deck, the card modal editor, the cards list
- the block document model (`cards/internal/content`)
- plugins: built-in `math`, `code`, `cloze`, `voice`, install state per user
- card photos (stored in the library)
- default speak buttons on every side

Not here: review ([review](../review/FEATURE.md)), JSON editing of a whole deck
([deck-document](../deck-document/FEATURE.md)), speech synthesis
([audio](../audio/FEATURE.md)).

## Status

Shipped (documents and plugins 2026-11-16).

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
