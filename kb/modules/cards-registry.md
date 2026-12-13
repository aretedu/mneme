---
id: cards-registry
type: module
title: cards registry
summary: Public and link-shared decks, previews, copies with origin credit; also lists plugins; author names from the users group through internal/mneme.
tags: [module, cards, registry, sharing]
related: [adr-0018-deck-visibility-and-copies, cards-group, drive-group]
sources: [internal/cards/registry, internal/cards/registry_bridge.go, internal/cards/decks/domain/visibility.go, web/src/components/RegistryPage.tsx]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# cards registry

Responsibility: everything another user may see of a deck. Routes `/api/registry/*`. Feature: [registry](../features/registry.md).

## Invariants
- Only `public` decks are listed; `shared` decks open only with the current token; private ones are 404.
- Rotating the link or going `shared` → `private` → `shared` creates a new token; old links die.
- A copy is an independent private deck; photos are copied as new drive files (charged to the copier, 507 when full).
- `origin` keeps the first author through copies of copies; the source counts copies.
- Listing limits: `limit` ≤ 50, `offset` ≤ 10000; preview ≤ 500 cards; author lookup ≤ 50 ids.

## Status
Subscriptions to decks: planned, not started. Deleted authors show as unknown; copies keep working.
