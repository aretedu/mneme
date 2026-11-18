# Backend structure

Module `cards/internal/transfer`:

- `format`: `Document`, `Card`, `ParseJSON`, `WriteJSON`, `Validate` (import),
  `ValidateEdit` (editor), `ImageRef` (`File` uuid or `URL`), limits
  (5000 cards, 2 MiB, 100 distinct links, 5000 characters per field)
- `usecase.Service`: `Import`, `Export`, `Document`, `PlanDocument`,
  `ApplyDocument`; at most 2 imports at once, others wait 5 s then 429
- ports: `Decks`, `Cards`, `Images` (`Normalize`, `OpenLibrary`, `Download`)
  implemented in `cards/internal/app/transfer_bridge.go`

| endpoint | status codes |
| --- | --- |
| `POST /api/decks/import?deckId=&folderId=&name=` | 201, 400 bad ids, 413, 415 not JSON, 422 problems, 429, 507 library full |
| `GET /api/decks/{id}/export` | 200 attachment |
| `GET /api/decks/{id}/document` | 200 + `ETag` |
| `POST /api/decks/{id}/document/plan` | 200 plan, 412 stale, 428 no `If-Match`, 422 |
| `PUT /api/decks/{id}/document` | 200 plan + document + version |
