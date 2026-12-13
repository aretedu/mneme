# Backend structure

- `internal/cards/content`: `Document{Blocks}`, `BlockNode`, `Node`,
  `Normalize(doc, plugins, limits)`; unknown JSON fields are rejected.
- `internal/cards/plugins`: `Registry` with `Check(plugin, version, placement,
  params)` and `Plain`; built-ins in `builtin`; installs in
  `user_plugins`.
- `internal/cards/cards`: `Service` with `Create`, `Update`, `Delete`,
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
