# End-to-end flow

## Open the deck browser

1. `/decks` or `/decks/f/<folder>` → `Workspace` loads `GET /api/decks` and
   `GET /api/folders` once and keeps them in state.
2. `DeckBrowser` filters children with `childFolders` and `folderDecks`
   (`web/src/lib/decks.ts`) and renders breadcrumbs from `folderPath`.

## Create a deck in a folder

1. "+ набір" → `NameDialog` ("Новий набір") → `POST /api/decks {name, description}`.
2. When inside a folder: `PUT /api/decks/{id}/folder {folderId}`.
3. Reload lists, navigate to `/deck/<id>`.

Importing a JSON file creates the deck directly in the folder instead
([deck-document](../deck-document/end-to-end-flow.md)).

## Move a folder

1. `MoveDialog` shows `folderTree` without the folder and its descendants.
2. `PUT /api/folders/{id} {name, parentId}` → decks service
   `UpdateFolder` → `domain.CheckPlacement` rejects cycles and depth > 6.

## Delete a deck

1. Deck settings → "видалити" → `ConfirmDialog` → `DELETE /api/decks/{id}`.
2. decks deletes the row and runs `OnDelete` hooks: cards deletes the deck's
   cards and photos (drive files), review forgets their states.

## Lock a deck against AI

1. Deck settings → switch → `PUT /api/decks/{id}/ai-lock {locked}`.
2. `SetDeckAILock` updates `decks.ai_locked`; `updated_at` is not touched.
