# Decks and folders

A deck is a named set of cards a user studies together. Decks live in nested
folders, and the deck browser works like a file manager: open a folder, see
its subfolders and decks, move things around, follow the breadcrumbs back.
Each deck has its own page with cards, review and statistics tabs and a
settings dialog.

## Scope

- decks: create, rename, describe, delete, move, the "no AI changes" lock
- folders: create, rename, move, delete when empty, nesting up to 6 levels
- the home page, the deck browser and the deck page shell

Not here: cards ([cards-and-plugins](../cards-and-plugins/FEATURE.md)),
visibility and copies ([registry](../registry/FEATURE.md)), the JSON document
([deck-document](../deck-document/FEATURE.md)).

## Status

Shipped. Folders and URL routing landed on 2026-11-16, the AI lock on
2026-11-17.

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
