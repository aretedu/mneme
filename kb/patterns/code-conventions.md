---
id: code-conventions
type: pattern
title: Code and commit conventions
summary: No comments in hand-written code; English code and commits, Ukrainian UI and chat; one-line conventional commits with scope, approved per batch; kb updated in the same batch.
tags: [pattern, conventions, git]
related: [invariants, stale-docs]
sources: [web/src/App.tsx, internal/cards/, fc9b17a]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# Code and commit conventions

## When
Every change in the mneme repo.

## How
- No comments in Go, SQL (including `COMMENT ON`), TS, CSS, YAML, shell, Taskfiles. Generated code (sqlc) is exempt.
  Explanations go to READMEs or kb. History: `refactor(web): drop code comments` (fc9b17a).
- Identifiers, commits, READMEs and kb in English; UI text in Ukrainian.
- Commits: one line, conventional with scope, like `feat(review): ...`, `refactor(admin): ...`, `chore: ...`;
  dense (one per coherent area, 3–5 per batch). No `Co-Authored-By` lines.
- Every commit is approved by the owner; prepare a batch, ask once, then commit each separately. Never push without approval.
- A feature change updates `kb/features/<feature>.md`, the context canvas in `kb/domain/` and other affected kb entries in the same batch.
- Do not use `~/dev/prj/messenger` as an architecture reference; mneme is production code.
- Never delete the owner's own data in the dev database during cleanups.

## Why
Owner's standing rules since 2026-11-11 and 2026-11-16.

## Check
Before finishing, search the diff for `//`, `/*`, `--`, `#` comments in hand-written files.
