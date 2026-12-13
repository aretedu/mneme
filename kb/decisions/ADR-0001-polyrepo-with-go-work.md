---
id: adr-0001-polyrepo-with-go-work
type: adr
title: Polyrepo with a local go.work
summary: One git repo per service and library under ~/dev/prj/mneme; a go.work outside all repos resolves unpublished kit, contracts and drive locally.
tags: [decision, polyrepo, build]
related: [system-overview, adr-0030-monorepo-with-preserved-history]
sources: [kb/decisions/ADR-0030-monorepo-with-preserved-history.md, fb32ebb]
status: superseded
confidence: verified
last_verified: 2026-12-13@fb32ebb
decision: superseded
---
# ADR-0001: Polyrepo with a local go.work

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Context
The first service (`cards`, formerly `anki`) grew a UI, compose stack and shared infra code in one
repo. More services were planned (users, drive, audio, poetry, assistant).

## Decision
Each part is its own repo (`kit`, `contracts`, `users`, `cards`, `drive`, `audio`, `poetry`,
`assistant`, `web`, `infra`, `docs`, `kb`) with module path `github.com/aretedu/mneme-<name>`.
`~/dev/prj/mneme/go.work` (not in any repo) `use`s the Go repos and `replace`s
`mneme-kit`, `mneme-contracts`, `mneme-drive` `v0.0.0` with the local folders.

## Consequences
- A change across services is several commits in several repos; batches are approved together.
- Until kit and contracts are tagged, images build with the parent folder as context
  (`Dockerfile.dockerignore`), a gotcha retired with [ADR-0030](ADR-0030-monorepo-with-preserved-history.md).
- `go get` / `go mod tidy` ignore go.work replaces, a gotcha retired with [ADR-0030](ADR-0030-monorepo-with-preserved-history.md).

## Alternatives considered
Monorepo: rejected in favour of separately versioned services and CI per repo.

## Revisit when
kit and contracts are published (tag `v0.1.0`): then drop the replaces and parent-context builds.
