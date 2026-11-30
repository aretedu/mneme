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
last_verified: 2026-11-30@ffb024c
---
# docs (feature docs)

Responsibility: explain a feature end to end so it can be changed without reverse engineering.
Features: auth, decks-and-folders, cards-and-plugins, review, deck-document, registry, library,
audio, poetry, ai-agents, editor-assistant.

## Rules (from `docs/README.md`)
- English only; describe what exists, mark plans as plans; paths relative to the workspace root.
- When a feature changes, update its folder in the same batch of commits.
- `entry-points.json` follows `features/_template/entry-points.json`.

## Relation to this kb
docs = what a feature does and where it lives; kb = why (ADRs), cross-repo invariants, patterns and
gotchas. Link to docs instead of copying them.

## Status
Last commit ffb024c (2026-11-29); stale passages fixed on 2026-11-30, see [stale-docs](../gotchas/stale-docs.md).
