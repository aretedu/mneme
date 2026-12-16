---
id: adr-0030-monorepo-with-preserved-history
type: adr
title: One repository with every commit preserved
summary: The polyrepos became one git repo at ~/dev/prj/mneme with one Go module; an octopus merge kept every original commit sha, so GitHub sees no duplicates once the old repos are deleted.
tags: [decision, monorepo, git, build]
related: [adr-0001-polyrepo-with-go-work, adr-0031-modular-monolith, system-overview, pending-platform-work]
sources: [go.mod, Taskfile.yaml, Dockerfile, .github/workflows/ci.yaml, fb32ebb]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
decision: accepted
---
# ADR-0030: One repository with every commit preserved

Date: 2026-12-13 · Decision: accepted · Deciders: project owner

## Context
Eleven sibling repos (kit, contracts, users, cards, drive, billing, assistant, admin, web, infra,
docs, kb, plus shelved audio and poetry) for one person and one product. A change to a port touched
three repos, unpublished modules needed a `go.work` outside every repo, Dockerfiles needed the parent
folder as context, and CI templates had no callers. The owner cares most about the git history and
the GitHub contribution graph: about 120 commits were already pushed.

## Decision
- One repo rooted at `~/dev/prj/mneme`, one Go module `github.com/aretedu/mneme` in `go.mod`.
- History: commit `fb32ebb` is a merge whose parents are the heads of all old repos, each moved into
  its folder first. Every old commit keeps its sha; no rewrite, no squash.
- Before the first push the owner deletes the old GitHub repos (`mneme` included, which was cards),
  then pushes this repo as `aretedu/mneme`. Contributions are counted per sha, so nothing doubles.
- Layout: `cmd/mneme`, `internal/<group>/<module>`, `kit/`, `web/`, `infra/`, `docs/`, `kb/`,
  `test/decks/`, shelved services in `attic/` with their own `go.mod` (not built, not in the module).
- One root `Taskfile.yaml` (includes `infra/Taskfile.yaml` as `infra:`), one `Dockerfile`,
  one CI workflow `.github/workflows/ci.yaml`.

## Consequences
- `go mod tidy`, Docker builds and CI need no replaces or workspaces.
- `git log -- internal/cards/` shows only commits made after the move; older ones live under the old
  folder name (`cards/`). Use `git log --follow` or the old path for archaeology.
- The `ai` repo's 10 commits are not in this history; its code is `kit/ai` ([ADR-0029](ADR-0029-ai-clients-in-kit.md)).

## Alternatives considered
- `git filter-repo` to rewrite paths into subfolders — new shas, so every pushed commit would count twice.
- Squash each repo into one commit — loses history the owner wants to keep.

## Revisit when
A second team or product needs independent releases of a part.
