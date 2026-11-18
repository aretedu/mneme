# End-to-end flow

## Publish a deck

1. Deck settings → access (`SharePanel`) → `PUT /api/decks/{id}/visibility
   {visibility}`; `shared` creates a share token, `public` sets `published_at`.
2. `POST /api/decks/{id}/share-link` rotates the token.

## Find and copy a public deck

1. `/registry?q=` → `GET /api/registry/decks?q=&limit=&offset=` → public decks
   with card counts; author names from users `BatchGetUsers`.
2. Preview: `GET /api/registry/decks/{id}` (up to 500 cards, photos through
   `/api/registry/decks/{id}/cards/{card}/image`).
3. "додати собі" → `POST /api/registry/decks/{id}/copy` → new private deck with
   `origin` (first deck and author), cards copied by `CopyDeck`, photo files
   copied by drive; the source's `copies` grows.

## Open a shared link

1. `/shared/<token>` → `DeckPreview` → `GET /api/registry/shared/{token}`.
2. Copy with `POST /api/registry/shared/{token}/copy`.

## Characters and plugins

- `GET /api/audio/registry/characters?q=` → copy with
  `POST /api/audio/registry/characters/{id}/copy`; publish with
  `PUT /api/audio/characters/{id}/public`.
- `GET /api/registry/plugins?q=` → `PUT /api/plugins/{id}/installed`.
