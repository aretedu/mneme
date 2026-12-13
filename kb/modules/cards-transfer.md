---
id: cards-transfer
type: module
title: cards transfer (import, export, deck document)
summary: JSON-only import/export and the editable deck document with plan/apply under If-Match; hostile-input limits; links downloaded through kit/fetch into the library.
tags: [module, cards, transfer, json]
related: [adr-0010-json-only-deck-format, hostile-input, deck-format-four-places, optimistic-concurrency]
sources: [internal/cards/transfer/format/format.go, internal/cards/transfer/format/edit.go, internal/cards/transfer/usecase/document.go, internal/cards/transfer/usecase/service.go, web/src/components/DocumentEditor.tsx]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# cards transfer (import, export, deck document)

Responsibility: moving decks in and out as the `mneme-deck` JSON document and editing a whole deck
as JSON. Format and limits: `internal/cards/README.md` ("deck document", "import and export"),
[deck-document](../features/deck-document.md).

## Invariants
- Limits before parsing: 2 MiB, 5000 cards, 5000 chars per field, UTF-8 without NUL, ≤100 image links;
  unknown JSON fields and trailing data rejected. At most 2 imports at once, others wait 5 s then 429.
- Problems are reported per card in one 422; a new deck is removed when its cards cannot be created.
- Deck document: a card missing from the edited document is deleted with its progress; card changes
  apply in one transaction; `plan` and `PUT` need `If-Match` (412 on a stale version).
- Links are downloaded only on apply (`PUT`), never on `plan`; each distinct image once per import.
- Library ids open only the caller's files; every photo is copied as a new file.

## Status
CSV/TSV/YAML/ZIP removed 2026-11-17 (f17483a). The client validator (`web/src/lib/deckSchema.ts`)
mirrors the server by hand.
