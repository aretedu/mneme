# Backend structure

Module `internal/cards/decks` (hexagonal: `domain`, `usecase`, `adapter/in/rest`,
`adapter/out/postgres`, `config`).

| endpoint | what |
| --- | --- |
| `GET/POST /api/decks` | list with origin, create |
| `GET/PUT/DELETE /api/decks/{id}` | read, rename and describe, delete |
| `PUT /api/decks/{id}/folder` | `{folderId}` or `null` for the root |
| `PUT /api/decks/{id}/ai-lock` | `{locked}` |
| `PUT /api/decks/{id}/visibility`, `POST /api/decks/{id}/share-link` | see [registry](../registry/FEATURE.md) |
| `GET/POST /api/folders`, `PUT/DELETE /api/folders/{id}` | folders; deleting a non-empty folder is 409 |

Validation errors are 422, missing or foreign ids 404. `Module.OnDelete`
lets the app wire cards deletion; `Module.List`, `Folders`, `Move`, `Get`
are used by the agent deck port in `internal/mneme` and by transfer.
