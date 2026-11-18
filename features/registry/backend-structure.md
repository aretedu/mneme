# Backend structure

| endpoint | owner | what |
| --- | --- | --- |
| `PUT /api/decks/{id}/visibility` | cards decks | `private` \| `shared` \| `public` |
| `POST /api/decks/{id}/share-link` | cards decks | new token, old link stops working |
| `GET /api/registry/decks?q=&limit=&offset=` | cards registry | `limit` ≤ 50, `offset` ≤ 10000 |
| `GET /api/registry/decks/{id}` | cards registry | preview, up to 500 cards |
| `POST /api/registry/decks/{id}/copy` | cards registry | copy to the caller |
| `GET /api/registry/shared/{token}` (+ `/copy`) | cards registry | the same for a link |
| `GET /api/registry/{decks/{id},shared/{token}}/cards/{card}/image` | cards registry | photos of registry decks |
| `GET /api/registry/authors?id=` | cards registry | display names (≤ 50) |
| `GET /api/registry/plugins?q=` | cards plugins | plugins with install state |
| `GET /api/audio/registry/characters`, `POST .../{id}/copy` | audio | characters |
