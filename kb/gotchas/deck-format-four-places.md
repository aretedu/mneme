---
id: deck-format-four-places
type: gotcha
title: Deck format lives in four places
summary: A change to the mneme-deck format or plugins must update format/edit.go, web deckSchema.ts, assistant schema.json and SKILL.md together, or clients and agents disagree with the server.
tags: [gotcha, cards, format, ai]
related: [adr-0010-json-only-deck-format, cards-transfer, assistant-service, cards-content-and-plugins]
sources: [cards/internal/transfer/format/edit.go, web/src/lib/deckSchema.ts, assistant/internal/skill/files/schema.json, assistant/internal/skill/files/SKILL.md, docs/features/deck-document/known-gotchas.md]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
**Symptom:** the JSON editor shows a document as valid but the server rejects it (or the reverse), or an agent writes fields that do not exist.

**Cause:** the format is defined by hand in the server parser, the web validator, the public JSON Schema and the agent guide.

**Fix:** change all four plus `assistant/internal/skill/files/examples/*.json` and `docs/features/deck-document` in one batch.

**Detect earlier:** import each example from `assistant/internal/skill/files/examples` and `cards/test/*.json` after a change; web `deckSchema.test.ts`.
