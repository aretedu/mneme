# Backend structure

- `cards/internal/content`: `Document{Blocks}`, `BlockNode`, `Node`,
  `Normalize(doc, plugins, limits)`; unknown JSON fields are rejected.
- `cards/internal/plugins`: `Registry` with `Check(plugin, version, placement,
  params)`, `Plain`, `Spoken`, `Voice`; built-ins in `builtin`; installs in
  `user_plugins`.
- `cards/internal/cards`: `Service` with `Create`, `Update`, `Delete`,
  `SetImage`, `RemoveImage`, `OpenImage`, `CreateMany` (import), `ApplyDeck`
  (document editor, including photos), `CopyDeck` (registry); delete hooks to
  review.

| endpoint | what |
| --- | --- |
| `GET /api/cards?deckId=` | cards of a deck |
| `POST /api/cards`, `GET/PUT/DELETE /api/cards/{id}` | CRUD; `PUT` may move a card to another deck |
| `PUT/GET/DELETE /api/cards/{id}/image` | photo; full library is 507 |
| `GET /api/plugins` | installed plugins with manifests |
| `PUT /api/plugins/{id}/installed` | `{installed}` |
| `GET /api/registry/plugins?q=` | published plugins with install state |
