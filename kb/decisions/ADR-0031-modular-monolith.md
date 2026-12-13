---
id: adr-0031-modular-monolith
type: adr
title: Modular monolith with in-process Go ports
summary: One binary runs every group (users, cards, drive, billing, assistant, admin); groups call each other through Go interfaces wired in internal/mneme; gRPC, protos and the contracts repo are gone.
tags: [decision, architecture, monolith]
related: [adr-0003-grpc-between-services, adr-0005-modules-never-import-each-other, adr-0032-one-database-schema-per-group, system-overview, ports-and-hooks, account-deletion-flow]
sources: [cmd/mneme/main.go, internal/mneme/mneme.go, internal/mneme/bridges.go, internal/mneme/agent.go, internal/admin/console/usecase/ports.go, internal/drive/client/client.go]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
decision: accepted
---
# ADR-0031: Modular monolith with in-process Go ports

Date: 2026-12-13 · Decision: accepted · Deciders: project owner

## Context
Seven services for one product and one developer: every new feature crossing a boundary needed a
proto, generated code, a gRPC server, a client, timeouts and error mapping on both sides. Nothing
scaled or deployed separately, and partial failures between services only added states to handle.

## Decision
- One process, `cmd/mneme`. A group is a package `internal/<group>` with `Config`, `New`,
  `Handler(signedIn)`, `Workers` and `DeleteUserData`; it wires its own modules as before.
- `internal/mneme` is the composition root: it builds the groups in the order billing, drive,
  users, cards, assistant, admin, and implements every cross-group port with a small adapter
  (`bridges.go`, `agent.go`, `admin*.go`). Late-bound pointers break the cycles drive ↔ cards and
  users → (billing, cards, assistant, drive).
- Groups never import each other's internals except through the root; modules inside a group keep
  [ADR-0005](ADR-0005-modules-never-import-each-other.md).
- One HTTP server routes by path prefix to the group handlers (`internal/mneme/mneme.go::Handler`);
  Caddy keeps `forward_auth` ([ADR-0002](ADR-0002-gateway-forward-auth.md)) and proxies everything to `mneme:8080`.
- Errors cross groups as Go errors: the console maps to `ErrNotFound`, `ErrInvalid`, `*StatusError`
  (409) or unavailable; the agent adapter returns `deckops.RefusalError`.
- The audit actor travels in the context (`kit/audit.WithActor`, `AsAdmin`), not in metadata.

## Consequences
- Account deletion is one in-process chain ([account-deletion-flow](../architecture/account-deletion-flow.md)).
- The admin console still marks a group "unavailable" when its call fails, but timeouts are local.
- A panic or memory leak in one group takes all down; one deploy ships everything.
- Splitting a group out later means writing a transport for its ports, which are already narrow.

## Alternatives considered
- Keep gRPC inside one process — all the ceremony, none of the isolation.
- One flat package — loses the module boundaries that keep the code navigable.

## Revisit when
A group needs its own scaling, release cadence or language.
