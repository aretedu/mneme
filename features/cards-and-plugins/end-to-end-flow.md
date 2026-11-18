# End-to-end flow

## Create a card

1. Deck page → "картка" → `CardForm` modal with a `SideEditor` per side.
2. `GET /api/plugins` gives the installed plugin manifests (cached in
   `web/src/lib/plugins.ts`); `PluginForm` builds parameter forms from their
   schemas.
3. `POST /api/cards {deckId, front, back}` → cards `Create` → each side goes
   through `content.Normalize` with the plugins registry `Check` → stored as
   jsonb with the text projections.
4. Optional photo: `PUT /api/cards/{id}/image` with the raw image → decode,
   rotate, resize, re-encode → drive `UploadFile` → `card_images` row.

## Show a card

1. `GET /api/cards?deckId=` → `CardsView` renders each side with `DocView`.
2. `math` loads KaTeX lazily, `code` loads highlight.js lazily, `cloze` shows a
   gap until revealed, `voice` shows a play button.
3. The default speak button calls audio `POST /api/audio/speech` with subject
   `cards/<card>/<side>` and plays the stored clip.

## Install a plugin

1. Registry → plugins → "додати собі" → `PUT /api/plugins/{id}/installed`.
2. `user_plugins` row; the editor shows the plugin after the cache is
   invalidated.
