---
id: hostile-input
type: pattern
title: Treat user and agent input as hostile
summary: Check size and count limits before parsing, reject unknown JSON fields, fetch links only via kit/fetch, re-encode images via kit/images, report problems per item.
tags: [pattern, security, input]
related: [kit-library, cards-transfer, adr-0010-json-only-deck-format]
sources: [kit/fetch/fetch.go, kit/images, internal/cards/transfer/format/format.go, internal/cards/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# Treat user and agent input as hostile

## When
Any endpoint taking documents, files or links: import, deck document, MCP tools, uploads, recordings, drawings.

## How
- Limits before parsing (body bytes, item counts, field lengths, UTF-8 without NUL); `MNEME_*_MAX_BODY_BYTES` per module.
- JSON with `DisallowUnknownFields` and no trailing data.
- Remote links only through `kit/fetch` (https:443, no credentials, address checks at dial time, redirects re-checked, size and content type limits).
- Images only through `kit/images` (decode limits, EXIF orientation, re-encode, metadata dropped); serve with `nosniff` and `CSP: sandbox`.
- Content types from allowlists; nothing that can run script.
- Concurrency limits for expensive work (2 imports at once, then 429).
- One 422 listing problems per item instead of failing on the first.

## Why
The owner set this as a hard requirement on 2026-11-11 (RCE, zip bombs, zip slip, formula injection, YAML alias bombs, SSRF).

## Check
Tests next to the parsers: `internal/cards/transfer/format/*_test.go`, `kit/fetch/fetch_test.go`, `kit/images/*_test.go`.
