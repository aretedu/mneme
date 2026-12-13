---
id: cards-group
type: module
title: cards group (decks, cards, wiring)
summary: Decks with nested folders and visibility, cards with one photo, and the wiring of the cards modules (plugins, decks, cards, review, registry, transfer) in internal/cards/cards.go.
tags: [module, cards, decks, folders]
related: [adr-0005-modules-never-import-each-other, ports-and-hooks, cards-content-and-plugins, cards-review, cards-registry, cards-transfer]
sources: [internal/cards/README.md, internal/cards/cards.go, internal/cards/bridge.go, internal/cards/decks/domain/folder.go, internal/cards/cards]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# cards group (decks, cards, wiring)

Responsibility: the flash-card product. Modules `plugins`, `decks`, `cards`, `review`, `registry`,
`transfer` plus the pure package `content`. API table and config: `internal/cards/README.md`.
Features: [decks-and-folders](../features/decks-and-folders.md), [cards-and-plugins](../features/cards-and-plugins.md).

## Wiring (`internal/cards/`)
- `cards.go::New` builds the modules from one pool (schema `cards`) and one audit store.
- `bridge.go::reviewCards` implements review's `Cards` port with cards + decks modules.
- `registry_bridge.go`, `transfer_bridge.go`, `userdata.go` adapt modules for registry, transfer and
  account deletion; the assistant's deck port lives in `internal/mneme/agent.go`, author names in
  `internal/mneme/bridges.go::authors`.
- Delete hooks (`cards.go`): `decks.OnDelete(cards.DeleteByDeck)`, `decks.OnDelete(review.ForgetDeck)`,
  `cards.OnDelete(review.Forget)`.

## Invariants
- A card belongs to exactly one deck (`deck_id NOT NULL`); deleting a deck deletes its cards, their
  review state, log and the deck's review settings.
- Folders nest at most 6 levels, moves cannot create cycles, only empty folders can be deleted (409).
  Tests: `internal/cards/decks/domain/folder_test.go`.
- Another user's deck or card answers 404. Unknown deck on card create → 422.
- One photo per card, stored in drive (re-encoded by `kit/images`, ≤1600 px); full library → 507.
- `ai_locked` is changed only through `PUT /api/decks/{id}/ai-lock` (people), never by the agent port.

## Status
Known gaps (2026-11-30): deck deletion is not transactional across modules; the browser loads all
decks and folders into memory; review queue loads all user cards per request.
