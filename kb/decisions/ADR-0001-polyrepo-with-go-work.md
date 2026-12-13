---
id: adr-0001-polyrepo-with-go-work
type: adr
title: Polyrepo with a local go.work
summary: One git repo per service and library under ~/dev/prj/mneme; a go.work outside all repos resolves unpublished kit, contracts and drive locally.
tags: [decision, polyrepo, build]
related: [system-overview, go-mod-tidy-ignores-go-work, docker-parent-context]
sources: [go.work, kit/README.md, cards/README.md, infra/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@967e78e
decision: accepted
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
  (`Dockerfile.dockerignore`), see [docker-parent-context](../gotchas/docker-parent-context.md).
- `go get` / `go mod tidy` ignore go.work replaces, see [go-mod-tidy-ignores-go-work](../gotchas/go-mod-tidy-ignores-go-work.md).

## Alternatives considered
Monorepo: rejected in favour of separately versioned services and CI per repo.

## Revisit when
kit and contracts are published (tag `v0.1.0`): then drop the replaces and parent-context builds.
