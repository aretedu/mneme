---
id: cards-app
type: module
title: cards service (decks, cards, wiring)
summary: Decks with nested folders and visibility, cards with one photo, and the wiring of the cards service modules (plugins, decks, cards, review, registry, transfer) in internal/app.
tags: [module, cards, decks, folders]
related: [adr-0005-modules-never-import-each-other, ports-and-hooks, cards-content-and-plugins, cards-review, cards-registry, cards-transfer]
sources: [cards/README.md, cards/internal/app/app.go, cards/internal/app/bridge.go, cards/internal/decks/domain/folder.go, cards/internal/cards]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# cards service (decks, cards, wiring)

Responsibility: the flash-card product. Modules `plugins`, `decks`, `cards`, `review`, `registry`,
`transfer` plus the pure package `content`. API table and config: `cards/README.md`.
Feature docs: `docs/features/decks-and-folders`, `cards-and-plugins`.

## Wiring (`cards/internal/app`)
- `bridge.go::reviewCards` implements review's `Cards` port with cards + decks modules.
- `registry_bridge.go`, `transfer_bridge.go`, `deckcontent.go`, `agent.go`, `userdata.go` adapt
  modules for registry, transfer, audio (`DeckContentService`), assistant (`AgentService`), users.
- Delete hooks (`app.go`): `decks.OnDelete(cards.DeleteByDeck)`, `decks.OnDelete(review.ForgetDeck)`,
  `cards.OnDelete(review.Forget)`.

## Invariants
- A card belongs to exactly one deck (`deck_id NOT NULL`); deleting a deck deletes its cards, their
  review state, log and the deck's review settings.
- Folders nest at most 6 levels, moves cannot create cycles, only empty folders can be deleted (409).
  Tests: `cards/internal/decks/domain/folder_test.go`.
- Another user's deck or card answers 404. Unknown deck on card create → 422.
- One photo per card, stored in drive (re-encoded by `kit/images`, ≤1600 px); full library → 507.
- `ai_locked` is changed only through `PUT /api/decks/{id}/ai-lock` (people), never by `AgentService`.

## Status
Known gaps (2026-11-30): deck deletion is not transactional across modules; the browser loads all
decks and folders into memory; review queue loads all user cards per request.
