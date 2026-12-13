---
id: hexagonal-module-layout
type: pattern
title: Module layout in Go services
summary: Every module is internal/<module>/{domain,usecase,adapter/in/{rest,grpc},adapter/out/{postgres,...},config} plus module.go; sqlc for SQL, mockery for ports, migrations per module.
tags: [pattern, go, layout]
related: [adr-0005-modules-never-import-each-other, ports-and-hooks, kit-library]
sources: [cards/internal/decks/module.go, cards/internal/decks, cards/.sqlc.yaml, cards/.mockery.yaml, cards/Taskfile.yaml]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# Module layout in Go services

## When
Adding a module to any Go service, or a feature inside one.

## How
- `internal/<module>/domain`: entities, errors, pure rules (schedulers, folder depth). Unit tests next to them.
- `internal/<module>/usecase`: services and the ports they need (`ports.go`: Repository, Clock, other modules); mocks in `usecase/mocks` via mockery.
- `internal/<module>/adapter/in/rest` (handlers, `kit/httpx`), `adapter/in/grpc`;
  `adapter/out/postgres` with `migrations/`, `queries/*.sql` and sqlc output `sqlc/`; other out adapters (`drive`, `cards`, `oidc`, ...).
- `internal/<module>/config`: env with the module prefix (`MNEME_DECKS_*`).
- `internal/<module>/module.go`: `New(cfg, db)`, `NewWith(...)` for tests, `Routes(mux)`, and the
  public methods other modules may reach only through `internal/app`. Canonical: `cards/internal/decks/module.go`.
- `internal/app`: config, wiring, bridges, hooks; `cmd/<service>/main.go` calls `app.Run` on `kit/service`.
- Codegen: `task generate` (sqlc + mockery); new migration: `task migrate:create MODULE=<m> -- <name>`.

## Why
Keeps modules separable into services and testable without a database.

## Check
`task lint`, `task test`, `task test:integration` (against the infra Postgres) per service.
