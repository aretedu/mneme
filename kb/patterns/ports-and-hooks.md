---
id: ports-and-hooks
type: pattern
title: Connect modules and groups through ports and hooks
summary: A module needing another declares a consumer-side port in its usecase package; the group package (or internal/mneme across groups) implements it; deletions propagate through OnDelete hooks.
tags: [pattern, modules, wiring]
related: [adr-0005-modules-never-import-each-other, adr-0031-modular-monolith, cards-group, hexagonal-module-layout]
sources: [internal/cards/bridge.go, internal/cards/cards.go, internal/users/users.go, internal/mneme/bridges.go, internal/mneme/mneme.go]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# Connect modules and groups through ports and hooks

## When
Module A needs data or an action of module B, or must react to B's deletes.

## How
1. In `A/usecase/ports.go` declare the narrow interface A needs, in A's types (`review/usecase.Cards`).
2. Same group: write the adapter in the group package over B's `module.go` API, mapping B's errors to
   A's (`internal/cards/bridge.go::reviewCards` maps `cardsdomain.ErrNotFound` → `reviewdomain.ErrCardNotFound`).
3. Different groups: the group takes the port in its `Deps` (or a hook interface such as
   `users.UserData`), and `internal/mneme` implements it over the other group's getters
   (`bridges.go::storagePlans`, `fileOwners`, `authors`, `agent.go::agentDecks`).
4. For deletion, B exposes `OnDelete(func)`; register A's cleanup where both are built
   (`decksModule.OnDelete(cardsModule.DeleteByDeck)` in `cards.go`). Hooks must be idempotent.
5. A cycle between groups (drive needs cards to release files, cards needs drive to store them) is
   broken with a pointer adapter filled after both exist (`fileOwners.cards`, `userData.cards`).

## Why
Direct imports would weld modules together; narrow ports keep a group extractable later.

## Check
No module imports another module (pure `content`, `deckops`, `textguard` excepted), and no group imports another group:
`for g in users cards drive billing assistant admin; do for m in $(ls -d internal/$g/*/ | xargs -n1 basename); do rg -o --no-filename "mneme/internal/[a-z]+/[a-z]+" internal/$g/$m | sort -u | grep -v "/$g/$m\$"; done; done | sort -u`
run from the repo root; on 2026-12-13 it prints `assistant/deckops`, `assistant/textguard`, `cards/content`,
`drive/client` (cards' drive adapter), `drive/files` (from `drive/client`, same group) and test-only `cards/plugins`.
