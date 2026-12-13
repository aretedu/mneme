---
id: adr-0010-json-only-deck-format
type: adr
title: JSON is the only deck exchange format
summary: Import, export, the JSON editor and MCP all use the mneme-deck JSON document; CSV, TSV, YAML and ZIP were dropped on 2026-11-17. Input is hostile.
tags: [decision, cards, transfer, format]
related: [cards-transfer, hostile-input, deck-format-four-places]
sources: [internal/cards/transfer/format, internal/cards/README.md, internal/assistant/skill/files/schema.json]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
decision: accepted
---
# ADR-0010: JSON is the only deck exchange format

Date: 2026-11-17 · Decision: accepted · Deciders: project owner

## Context
Batch 2 (2026-11-11) shipped CSV/TSV/JSON/YAML/ZIP with defenses against zip bombs, zip slip,
formula injection and YAML alias bombs. With AI agents and a JSON editor, one format was enough.

## Decision
`{"format":"mneme-deck","version":1,"deck":{...},"cards":[...]}`. Photos are library file ids or
public https links (downloaded into the library within quota). Import works without creating a
deck first. The same document with card ids is the editable deck (plan + apply with `If-Match`).

## Consequences
The format is defined in four places that must change together, see
[deck-format-four-places](../gotchas/deck-format-four-places.md).
