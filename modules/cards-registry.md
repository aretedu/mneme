---
id: cards-registry
type: module
title: cards registry
summary: Public and link-shared decks, previews, copies with origin credit; also lists plugins; author names from users over gRPC.
tags: [module, cards, registry, sharing]
related: [adr-0018-deck-visibility-and-copies, cards-app, drive-service]
sources: [cards/internal/registry, cards/internal/app/registry_bridge.go, cards/internal/decks/domain/visibility.go, web/src/components/RegistryPage.tsx]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# cards registry

Responsibility: everything another user may see of a deck. Routes `/api/registry/*`; characters in the
registry tab are served by audio (`/api/audio/registry/characters`). Docs: `docs/features/registry`.

## Invariants
- Only `public` decks are listed; `shared` decks open only with the current token; private ones are 404.
- Rotating the link or going `shared` → `private` → `shared` creates a new token; old links die.
- A copy is an independent private deck; photos are copied as new drive files (charged to the copier, 507 when full).
- `origin` keeps the first author through copies of copies; the source counts copies.
- Listing limits: `limit` ≤ 50, `offset` ≤ 10000; preview ≤ 500 cards; author lookup ≤ 50 ids.

## Status
Subscriptions to decks: planned, not started. Deleted authors show as unknown; copies keep working.
