---
id: code-conventions
type: pattern
title: Code and commit conventions
summary: No comments in hand-written code; English code and commits, Ukrainian UI and chat; one-line conventional commits with scope, approved per batch; docs and kb updated in the same batch.
tags: [pattern, conventions, git]
related: [invariants, docs-repo]
sources: [web/src/App.tsx, cards/internal, fc9b17a]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
# Code and commit conventions

## When
Every change in any mneme repo.

## How
- No comments in Go, proto, SQL (including `COMMENT ON`), TS, CSS, YAML, Taskfiles. Generated code (sqlc, protoc) is exempt.
  Explanations go to README, docs or kb. History: `refactor(web): drop code comments` (fc9b17a).
- Identifiers, commits, READMEs, docs and kb in English; UI text in Ukrainian.
- Commits: one line, conventional with scope, like `feat(review): ...`, `refactor(audio): ...`, `chore: ...`;
  dense (one per coherent area, 3–5 per batch). No `Co-Authored-By` lines.
- Every commit is approved by the owner; prepare a batch, ask once, then commit each separately. Never push without approval.
- A feature change updates `docs/features/<feature>/` and the affected kb entries in the same batch.
- Do not use `~/dev/prj/messenger` as an architecture reference; mneme is production code.
- Never delete the owner's own data in the dev database during cleanups.

## Why
Owner's standing rules since 2026-11-11 and 2026-11-16.

## Check
Before finishing, search the diff for `//`, `/*`, `--`, `#` comments in hand-written files.
