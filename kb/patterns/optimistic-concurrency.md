---
id: optimistic-concurrency
type: pattern
title: Optimistic concurrency for whole-document edits
summary: Edits of whole documents carry a version: deck document ETag/If-Match (412), poems version (409), poetry answers name their stage (409); agents retry once.
tags: [pattern, concurrency, http]
related: [cards-transfer, poetry-service, assistant-group]
sources: [internal/cards/transfer/usecase/document.go, web/src/lib/api.ts, attic/poetry/README.md, internal/assistant/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# Optimistic concurrency for whole-document edits

## When
A client reads a whole object, edits it and writes it back (deck JSON editor, MCP `update_deck`, poem editor, learning answers).

## How
- Return a version with the read (`ETag` on `GET /api/decks/{id}/document`, `version` in a poem).
- Require it on write (`If-Match` on plan and `PUT`; `version` in the poem body); answer 412/409 when stale.
- For idempotency-sensitive actions name the expected state (poetry answers carry the stage shown).
- Machine clients may re-read and retry once (assistant `update_cards`, `delete_cards`); people get a message.

## Why
Prevents silently overwriting edits made in another tab, by an agent, or by a double submit.

## Check
`internal/cards/transfer/usecase/document_test.go`; poetry learning tests for 409.
