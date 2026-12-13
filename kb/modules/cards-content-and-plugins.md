---
id: cards-content-and-plugins
type: module
title: cards content and plugins
summary: Card sides as block documents (internal/content) validated against plugin manifests (internal/plugins); built-ins math, code, cloze; per-user installs; plain and spoken text hooks.
tags: [module, cards, plugins, content]
related: [adr-0011-card-sides-as-block-documents, cards-group, deck-format-four-places]
sources: [internal/cards/content/content.go, internal/cards/plugins/registry.go, internal/cards/plugins/builtin/builtin.go, internal/cards/plugins/domain/schema.go, web/src/components/DocView.tsx, web/src/components/SideEditor.tsx]
status: active
confidence: verified
last_verified: 2026-12-12@cd472dd
---
# cards content and plugins

Responsibility: what a card side may contain and how it is validated. `content` is a pure package
(document model, limits, unknown fields rejected); `plugins` holds manifests, schema validation,
built-ins and per-user installs (`user_plugins`).

## Depends on / used by
- `cards`, `transfer`, `registry`, `review` import `content` (allowed: pure package).
- Web builds editors from `GET /api/plugins` (`PluginForm.tsx`) and renders with `DocView.tsx`
  (KaTeX and highlight.js loaded lazily as separate chunks).
- Hooks are `Check` and `Plain` only; the spoken-text hook and `DeckContentService` were removed with audio ([ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)). The math `speak` parameter stays for older decks and is unused.

## Invariants
- Every plugin node carries `plugin` and `version`; unknown plugin, version or param is rejected, never dropped.
- `math` refuses `\href`, `\url`, macros and includes on the server; client renders with `trust: false`.
- Validation accepts every available plugin; the editor offers only installed ones, so copied decks stay valid.
- `title`/`content` are derived plain text; writing only them creates one paragraph per line.

## Status
Built-ins: math, code, cloze. `voice` removed on 2026-11-29 (a5ce62d), migrations strip its blocks.
User-written plugins: not started; renderer contract (params → safe primitives) is kept for them.
