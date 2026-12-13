---
id: hexagonal-module-layout
type: pattern
title: Module layout inside a group
summary: Every module is internal/<group>/<module>/{domain,usecase,adapter/in/rest,adapter/out/{postgres,...},config} plus module.go; the group package wires modules; sqlc, mockery, migrations per module.
tags: [pattern, go, layout]
related: [adr-0005-modules-never-import-each-other, adr-0031-modular-monolith, ports-and-hooks, kit-library]
sources: [internal/cards/decks/module.go, internal/cards/cards.go, internal/mneme/mneme.go, sqlc.yaml, .mockery.yaml, Taskfile.yaml]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# Module layout inside a group

## When
Adding a module to a group, or a feature inside one.

## How
- `internal/<group>/<module>/domain`: entities, errors, pure rules (schedulers, folder depth). Unit tests next to them.
- `.../usecase`: services and the ports they need (`ports.go`: Repository, Clock, other modules);
  mocks in `usecase/mocks` via mockery (`.mockery.yaml` at the root lists the packages).
- `.../adapter/in/rest` (handlers, `kit/httpx`); `adapter/out/postgres` with `migrations/`,
  `queries/*.sql` and sqlc output `sqlc/` (paths in the root `sqlc.yaml`); other out adapters (`drive`, `oidc`, ...).
- `.../config`: env with the module prefix (`MNEME_DECKS_*`); no database URL, the group passes a pool.
- `.../module.go`: `New(cfg, db)`, `NewWith(...)` for tests, `Routes(mux)`, and the public methods
  other modules reach only through the group package. Canonical: `internal/cards/decks/module.go`.
- `internal/<group>/<group>.go`: group `Config` (module configs with their prefixes), `New` wiring
  modules, bridges and hooks, `Handler(signedIn)`, `Workers`, `DeleteUserData`.
- `internal/mneme`: root config (embeds every group `Config`), schema pools, cross-group adapters,
  root router; `cmd/mneme/main.go` calls `mneme.Run`.
- Codegen: `task generate`; new migration: `task migrate:create DIR=internal/<group>/<module> -- <name>`,
  then add a `run` line to `infra/postgres/migrate.sh` if the module is new.

## Why
Keeps modules testable without a database and the groups separable.

## Check
`task lint`, `task test`, `task test:integration` (against the infra Postgres) from the repo root.
