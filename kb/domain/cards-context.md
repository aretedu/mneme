---
id: cards-context
type: architecture
title: Cards bounded context
summary: DDD canvas of cards (core): Folder, Deck, Card, review State with its log, review pass, deck review Settings, plugin installs; schedulers as domain services; deletion events.
tags: [architecture, ddd, cards, aggregates]
related: [context-map, glossary, cards-group, cards-review, cards-registry, cards-transfer, cards-content-and-plugins, optimistic-concurrency, hook-runs-after-commit]
sources: [internal/cards/decks/domain/deck.go, internal/cards/decks/domain/visibility.go, internal/cards/decks/domain/folder.go, internal/cards/cards/domain/card.go, internal/cards/review/domain/state.go, internal/cards/review/domain/settings.go, internal/cards/review/domain/session.go, internal/cards/review/adapter/out/postgres/repository.go, internal/cards/plugins/registry.go, internal/cards/cards.go, internal/cards/transfer/usecase/document.go]
status: active
confidence: verified
last_verified: 2026-12-18@99b0bb7
---
# Cards bounded context

Purpose: let a person build rich cards and remember them. Subdomains: learning and authoring
(core), sharing and deck exchange (supporting). Code `internal/cards`, schema `cards`. Language:
[glossary](../glossary.md) sections "Cards". Code layout and wiring: [cards-group](../modules/cards-group.md).
Features: [decks-and-folders](../features/decks-and-folders.md), [cards-and-plugins](../features/cards-and-plugins.md),
[review](../features/review.md), [registry](../features/registry.md), [deck-document](../features/deck-document.md).

## Aggregates

An aggregate is changed in one transaction and points at other aggregates only by id.

| aggregate | root and parts | invariants | refers by id to |
|---|---|---|---|
| Folder | `decks.Folder` | name ≤100 runes; depth ≤6; no cycles; at most 500 per user; only an empty folder is deleted (409) | parent folder, user |
| Deck | `decks.Deck`; values `Visibility`, `Origin` | name ≤200 runes, description ≤5000; `private` has no share token and no publish date, `shared` has a token, `public` has a publish date and no token (`visibility.go::SetVisibility`); `ai_locked` changes only through `PUT /api/decks/{id}/ai-lock` | folder, origin deck and author, user |
| Card | `cards.Card`; values front and back `content.Document`, `Image` | exactly one deck of the same user (unknown deck → 422); at most one photo; sides valid against every available plugin manifest; per side ≤40 blocks, ≤200 nodes, ≤5000 characters, ≤32 KiB | deck, drive file of the photo |
| Review state | `review.State` per user and card, with `review.LogEntry` | state and log entry are written in one transaction (`repository.go::Record`); again resets the streak and un-retires; again brings the card back in 10 minutes | card |
| Review pass | `review.Session` per user and deck, with `review.Step` per answer | changes only under its version; ends when every card got good; undo restores the step's earlier state only while the card was not answered elsewhere since | deck, cards |
| Deck settings | `review.Settings` per user and deck | algorithm `auto`, `fsrs`, `sm2` or `leitner`; retireAfter 0 to 20; retention 0.70 to 0.97 | deck |
| Plugin installs | per user and plugin flag over code-defined `plugins.Manifest` values | built-ins count as installed until removed | plugin id |

Depth and cycles are checked by `folder.go::CheckPlacement` over all of the user's folders, so the
real consistency boundary of folders is the user's whole tree; no test covers two concurrent moves.

## Domain services

- Schedulers `FSRS`, `SM2`, `Leitner` behind `review/domain.Scheduler`: pure functions from state,
  grade and settings to the next state. FSRS takes over an SM-2 state by mapping interval and ease.
- Plugin check: `plugins.Module.Check` validates a plugin node against its manifest.
- Copy (registry): builds a new private Deck and new Cards with `Origin`; review progress is not copied.
- Deck document (transfer): `PlanDocument` previews and `ApplyDocument` writes a JSON view of one
  Deck and its Cards. Apply changes several aggregates in one transaction, a deliberate exception
  to one aggregate per transaction, guarded by the document version (`If-Match`, 412), see
  [optimistic-concurrency](../patterns/optimistic-concurrency.md). Feature: [deck-document](../features/deck-document.md).

## Events inside the context

| event | handlers | mechanism |
|---|---|---|
| deck deleted | `cards.DeleteByDeck`, `review.ForgetDeck` | `decks.OnDelete` in `cards.go` |
| card deleted | `review.Forget` | `cards.OnDelete` in `cards.go` |
| card answered | statistics, future FSRS weight fitting | a `review_log` row, never updated |

Hooks run after the first commit ([hook-runs-after-commit](../gotchas/hook-runs-after-commit.md)).

## Communication

- In: REST `/api/decks`, `/api/folders`, `/api/cards`, `/api/plugins`, review, registry and transfer
  routes; assistant through `internal/mneme/agent.go::agentDecks`; drive release requests;
  account deletion; the admin port.
- Out: drive client for photos and library imports; author names from users; links through `kit/fetch`.

## Known model gaps

- Deleting a deck is not one transaction across decks, cards and review.
- Two answers to one card at the same time: last write wins.
- A copied deck starts without review progress, by design ([ADR-0018](../decisions/ADR-0018-deck-visibility-and-copies.md)).
