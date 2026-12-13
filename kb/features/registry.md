---
id: registry
type: feature
title: Registry (sharing and copies)
summary: Decks are private, shared by a rotatable link or public in the registry; others preview and copy them into independent private decks that credit the first author; the registry also lists plugins.
tags: [feature, registry, sharing, copies]
related: [cards-context, cards-registry, adr-0018-deck-visibility-and-copies, decks-and-folders, cards-and-plugins, library]
sources: [internal/cards/registry/module.go, internal/cards/registry/adapter/in/rest/handler.go::Routes, internal/cards/registry/usecase/service.go, internal/cards/registry_bridge.go, internal/cards/decks/domain/visibility.go, internal/mneme/bridges.go::authors, web/src/components/RegistryPage.tsx, web/src/components/RegistryView.tsx, web/src/components/DeckTools.tsx::SharePanel, infra/seed/seed.sh]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Registry (sharing and copies)

A deck stays private, is shared by a secret link, or is published in the registry («реєстр») where
anyone signed in can search and copy it. The registry also lists plugins to install. A copy is
independent, remembers where it came from, and the original counts its copies. Status: shipped;
registry plugins are the built-ins, user-written plugins are planned.

## Rules

- Sharing exposes nothing else: other users see only public or link-shared decks, and only through
  `/api/registry/*`; every other deck answers not found.
- `share_token` (random, ≥20 characters) exists exactly when `shared`; `published_at` exactly when
  `public`; origin deck and author are both set or both empty (`visibility.go::SetVisibility`).
- Rotating the token revokes the old link.
- A copy is the reader's own private deck with cards and photos; photo files are copied into the
  reader's library and count against their quota. Review progress is never copied.
- Credit follows the original: a copy of a copy names the first author.
- Plugins are installed, not copied.
- The seed author "mneme" owns example public decks, so a new user sees something.

## Flows

Publish: deck settings → access (`SharePanel`) → `PUT /api/decks/{id}/visibility {visibility}`;
`shared` creates a token, `public` sets `published_at`. `POST /api/decks/{id}/share-link` rotates.

Find and copy:
1. `/registry?q=` → `GET /api/registry/decks?q=&limit=&offset=` → public decks with card counts;
   author names through `bridges.go::authors`.
2. Preview: `GET /api/registry/decks/{id}` (up to 500 cards; photos at
   `/api/registry/decks/{id}/cards/{card}/image`).
3. «додати собі» → `POST /api/registry/decks/{id}/copy` → new private deck with `origin`, cards
   copied by `CopyDeck`, photo files copied by drive; the source's `copies` grows.

Shared link: `/shared/<token>` → `DeckPreview` → `GET /api/registry/shared/{token}`; copy with
`POST /api/registry/shared/{token}/copy`.

Plugins: `GET /api/registry/plugins?q=` → `PUT /api/plugins/{id}/installed`.

## Entry points

- `internal/cards/registry/usecase/service.go`: browse, preview, copy; routes in `adapter/in/rest/handler.go`.
- `internal/cards/registry_bridge.go`: registry ports over decks, cards, plugins and authors.
- Web: `RegistryPage.tsx` (sections, search, plugins), `RegistryView.tsx` (list, preview, copy,
  `DeckPreview`), `DeckTools.tsx::SharePanel`. Demo content: `infra/seed/seed.sh`.

## Integration

| with | how |
|---|---|
| users | `bridges.go::authors`; a missing name shows as «невідомий» |
| cards-and-plugins | `CopyDeck` copies cards and photos; plugin installs |
| library | drive copies photo files against the copier's quota |
| deck-document | a copy behaves like any other deck in import, export and editing |

## Gotchas

- A full library makes a copy fail with 507, because photos are copied, not shared.
- Changing a public deck changes what others preview, not their existing copies.
- `shared` → `private` → `shared` creates a new token, so old links stop working.
- Author names are read at request time; a deleted author shows as unknown while copies keep working.
