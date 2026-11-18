# End-to-end flow

## Import a new deck

1. Deck browser → "імпорт" → `ImportDialog`: pick a `.json` file or paste
   into the CodeMirror editor (validated live with `deckSchema.ts`).
2. `POST /api/decks/import?folderId=&name=` with `application/json`.
3. transfer `Import`: `ParseJSON` (unknown fields rejected) → `Validate`
   (import mode: name optional, ≥ 1 card, ids ignored, image refs parsed).
4. `resolve` each distinct image once: library ids through the drive client,
   links through `kit/fetch` (https only, private addresses refused at dial
   time); each is normalized like an upload. Problems are collected per card
   into one 422.
5. Decks `Create` (+ `Move` into the folder), cards `CreateMany` with photos.
   If cards fail, the new deck is deleted.
6. The web app reloads and opens `/deck/<id>`.

## Edit in the JSON editor

1. Deck settings → json → `GET /api/decks/{id}/document` (body + `ETag`
   version, cards with ids).
2. The user edits; errors are underlined; Shift+Alt+F formats.
3. "переглянути зміни" → `POST /api/decks/{id}/document/plan` with
   `If-Match` → plan: renamed, created, updated, deleted (with questions),
   photos added and removed, unchanged. No downloads happen at plan time.
4. "застосувати" → `PUT /api/decks/{id}/document` with `If-Match` → the diff
   is applied in one transaction (photos stored first, dropped again on
   failure), the new document and version come back.
5. A stale version is 412; the user keeps their edits or reloads.

## Export

`GET /api/decks/{id}/export` → `<deck-name>.json` without card ids, photos as
library file ids.
