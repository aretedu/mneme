---
id: docs-repo
type: module
title: docs (feature docs)
summary: Feature documentation for people and agents: docs/features/<feature>/ with ten files each (business context, flows, entry points, structure, data model, gotchas).
tags: [module, docs]
related: [stale-docs, system-overview]
sources: [docs/README.md, docs/features/_template, docs/features]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# docs (feature docs)

Responsibility: explain a feature end to end so it can be changed without reverse engineering.
Features: auth, decks-and-folders, cards-and-plugins, review, deck-document, registry, library,
billing, admin, ai-agents, assistant-chat. audio and poetry were deleted on 2026-12-12 ([ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).

## Rules (from `docs/README.md`)
- English only; describe what exists, mark plans as plans; paths relative to the repo root.
- When a feature changes, update its folder in the same batch of commits.
- `entry-points.json` follows `features/_template/entry-points.json`.

## Relation to this kb
docs = what a feature does and where it lives; kb = why (ADRs), invariants, patterns and
gotchas. Link to docs instead of copying them.

## Status
Part of the one repo since 2026-12-13; `entry-points.json` uses `area` (group or folder) instead of
`repo`. Stale passages: see [stale-docs](../gotchas/stale-docs.md).
