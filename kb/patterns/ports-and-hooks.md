---
id: ports-and-hooks
type: pattern
title: Connect modules through ports and hooks
summary: A module needing another declares a consumer-side port in its usecase package; internal/app implements it; deletions propagate through OnDelete hooks registered in internal/app.
tags: [pattern, modules, wiring]
related: [adr-0005-modules-never-import-each-other, cards-app, hexagonal-module-layout]
sources: [cards/internal/app/bridge.go, cards/internal/app/app.go, users/internal/app/app.go, poetry/internal/app/app.go]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# Connect modules through ports and hooks

## When
Module A needs data or an action of module B in the same service, or must react to B's deletes.

## How
1. In `A/usecase/ports.go` declare the narrow interface A needs, in A's types (`review/usecase.Cards`).
2. In `internal/app` write an adapter over B's `module.go` API that maps B's errors to A's
   (`bridge.go::reviewCards` maps `cardsdomain.ErrNotFound` → `reviewdomain.ErrCardNotFound`).
3. For deletion, B exposes `OnDelete(func)`; register A's cleanup in `internal/app/app.go`
   (`decksModule.OnDelete(cardsModule.DeleteByDeck)`). Hooks must be idempotent.
4. Across services the same shape uses gRPC: `UserDataService` for account deletion, `FileOwnerService` for files.

## Why
Direct imports would weld modules together and block splitting them into services.

## Check
No module imports another (pure `content` and `verse` excepted):
`for s in cards users poetry audio drive; do for m in $(ls $s/internal | grep -v app); do rg -o --no-filename "mneme-$s/internal/[a-z]+" $s/internal/$m | sort -u | grep -v "/$m\$"; done; done`
run from the workspace root; on 2026-11-30 it prints only `content`, `verse` and test-only `plugins`.
