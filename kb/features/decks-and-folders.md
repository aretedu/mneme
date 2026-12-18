---
id: decks-and-folders
type: feature
title: Decks and folders
summary: Decks in nested folders with a file-manager browser, deck pages with tabs and settings, and the AI lock; folders nest 6 levels, at most 500 per user, delete only when empty.
tags: [feature, cards, decks, folders]
related: [cards-context, cards-group, cards-and-plugins, registry, deck-document, ai-agents, hook-runs-after-commit]
sources: [internal/cards/transfer/usecase/split.go, internal/cards/decks/module.go, internal/cards/decks/adapter/in/rest/handler.go::Routes, internal/cards/decks/usecase/service.go, internal/cards/decks/domain/folder.go::CheckPlacement, internal/cards/decks/adapter/out/postgres/queries/decks.sql, internal/cards/decks/adapter/out/postgres/migrations, web/src/components/DeckBrowser.tsx, web/src/components/DeckPage.tsx, web/src/components/HomePage.tsx, web/src/lib/decks.ts::folderTree, web/src/lib/route.ts::parseRoute]
status: active
confidence: verified
last_verified: 2026-12-18@99b0bb7
---
# Decks and folders

A deck («набір») is a named set of cards studied together. Decks live in nested folders («теки»);
the deck browser works like a file manager with breadcrumbs. Each deck has a page with cards,
review and statistics tabs and a settings dialog. Cards are in [cards-and-plugins](cards-and-plugins.md),
visibility in [registry](registry.md), JSON in [deck-document](deck-document.md).
Status: shipped; folders and URL routing 2026-11-16, AI lock 2026-11-17.

## Rules

- The assistant chat can create folders and subfolders and move decks into them, through the same
  decks module as the web (see [assistant-chat](assistant-chat.md)).
- Folders nest at most 6 levels including the moved folder's subtree, no cycles
  (`folder.go::CheckPlacement`); at most 500 folders per user; the parent belongs to the same user.
- Only an empty folder can be deleted (409), so a click never deletes study progress; the foreign
  key backs it up.
- Deleting a deck deletes its cards, their photos and review progress; the UI says so and asks.
- A big deck splits into parts of N cards (settings → загальне → «Розділити набір»): the deck keeps
  the first part, the rest become new decks «name (i/N)» in the same folder; cards keep photos and
  review progress; 2..50 parts. Agents do the same with `split_deck`.
- Every page has a URL (`/decks/f/<folder>`, `/deck/<id>/review`), so back and bookmarks work.
- «Не змінюється ШІ» (`ai_locked`): agents only read the deck; only a person switches it.
- Limits: name 1..200, description ≤5000, folder name 1..100.

## Flows

Browse: `/decks` or `/decks/f/<folder>` → `Workspace` loads `GET /api/decks` and `GET /api/folders`
once; `DeckBrowser` filters with `childFolders`, `folderDecks` and `folderPath` (`web/src/lib/decks.ts`).

Create in a folder: «+ набір» → `POST /api/decks {name, description}` → inside a folder also
`PUT /api/decks/{id}/folder {folderId}` → reload, go to `/deck/<id>`. Import creates the deck in the
folder server-side instead.

Move a folder: `MoveDialog` shows `folderTree` without the folder and its descendants →
`PUT /api/folders/{id} {name, parentId}` → `UpdateFolder` → `CheckPlacement`.

Delete a deck: settings → «видалити» → confirm → `DELETE /api/decks/{id}` → the row goes, then
`OnDelete` hooks: cards deletes the deck's cards and photos, review forgets their states.

Split a deck: settings → «розділити» → part size with a preview of the parts (`lib/decks.ts::splitPlan`)
→ `POST /api/decks/{id}/split {size}` → `transfer.Split` → back to the folder.

AI lock: settings switch → `PUT /api/decks/{id}/ai-lock {locked}` → `SetDeckAILock`; `updated_at` is not touched.

## Entry points

- `internal/cards/decks/module.go`: routes and the API other modules use (Get, List, Folders, Move, OnDelete).
- `internal/cards/decks/usecase/service.go`: create, update, move, AI lock, folders with limits.
- SQL `internal/cards/decks/adapter/out/postgres/queries/decks.sql`, migrations next to it.
- Web: `DeckBrowser.tsx` (dialogs for name, move, confirm, import), `DeckPage.tsx` (tabs, settings,
  AI lock), `HomePage.tsx`, `lib/decks.ts`, `lib/route.ts::parseRoute`.

## Integration

| with | how |
|---|---|
| cards, review | `decks.OnDelete(cards.DeleteByDeck)`, `decks.OnDelete(review.ForgetDeck)`, `cards.OnDelete(review.Forget)` |
| registry | visibility, share token, origin and copies live on the deck row |
| deck-document | transfer creates decks (create, then move into a folder) and updates name and description |
| ai-agents | the agent deck port lists decks with folder paths and checks `ai_locked` before every write |

## Gotchas

- The browser keeps all decks and folders in memory: fine for hundreds, not for tens of thousands.
- Create-then-move is two requests from the browser; a failure between them leaves the deck in the
  root. Import does both server-side and removes the deck on failure.
- `ai_locked` is checked when an agent call starts; switching it on during a long agent write does
  not cancel that write.
