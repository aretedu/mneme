---
id: adr-0003-grpc-between-services
type: adr
title: gRPC between services, events later
summary: Services call each other synchronously over gRPC with contracts in mneme-contracts; NATS events are deferred until a real need such as cleanup on deletion.
tags: [decision, grpc, contracts]
related: [system-overview, account-deletion-flow, adr-0031-modular-monolith]
sources: [kb/decisions/ADR-0031-modular-monolith.md, fb32ebb]
status: superseded
confidence: verified
last_verified: 2026-12-13@fb32ebb
decision: superseded
---
# ADR-0003: gRPC between services, events later

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Context
Account deletion and file storage need cross-service calls; no async requirements yet.

## Decision
gRPC with buf v2 contracts in `contracts/proto/mneme/<service>/v1`, generated Go committed in
`gen/go`. Packages are versioned, fields never renumbered or reused, breaking changes go to a new
version (`task breaking` against main). `kit/grpcx` adds tracing and health.

## Consequences
- Deletion cascades are synchronous chains with timeouts; partial failure relies on idempotent hooks.
- Gaps that events would close: lesson files of deleted decks stay in the library, orphaned S3 objects need a sweeper.

## Revisit when
A flow needs fan-out or retries independent of the caller (deletion cleanup, search indexing).
