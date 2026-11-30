---
id: adr-0005-modules-never-import-each-other
type: adr
title: Modules never import each other
summary: Inside a service, modules talk only through consumer-side ports and delete hooks wired in internal/app; shared code is limited to pure packages like content and verse.
tags: [decision, architecture, modules]
related: [invariants, ports-and-hooks, hexagonal-module-layout]
sources: [cards/internal/app/bridge.go, cards/internal/app/app.go, poetry/internal/app/app.go]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
decision: accepted
---
# ADR-0005: Modules never import each other

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Context
Modules (decks, cards, review, ...) should stay separable into services later.

## Decision
A module declares the interface it needs in its own `usecase` package (consumer-side port);
`internal/app` implements it with another module's public API (`module.go`). Deletions
propagate through `OnDelete` hooks registered in `internal/app`. No imports between modules
except pure packages without storage (`cards/internal/content`, `poetry/internal/verse`).

## Consequences
- Wiring code in `internal/app` grows (`bridge.go`, `registry_bridge.go`, `transfer_bridge.go`).
- Hooks run after the owning change is committed: a failing hook returns an error although the
  first change is saved (accepted trade-off in cards and poetry).

## Revisit when
A port starts mirroring another module's whole API: the boundary is probably wrong.
