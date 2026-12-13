---
id: background-jobs
type: pattern
title: Background jobs in Postgres
summary: Jobs are rows claimed with FOR UPDATE SKIP LOCKED, report progress, are re-queued on start if they were running, and are capped per user.
tags: [pattern, jobs, postgres]
related: [audio-service]
sources: [attic/audio/internal/lessons/adapter/out/postgres/queries/jobs.sql, attic/audio/internal/lessons/usecase, attic/audio/README.md]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# Background jobs in Postgres

## When
Work that takes seconds to minutes (audio lessons; candidates: sweepers, imports).

## How
- A jobs table in the module's schema; workers (`MNEME_LESSONS_WORKERS`) claim with `FOR UPDATE SKIP LOCKED`.
- Progress is written to the row; the web polls the job endpoints.
- On start, jobs left `running` by a stopped instance are queued again.
- Per-user caps (`MNEME_LESSONS_MAX_ACTIVE`) and a duration cap; cancel and delete via `DELETE /api/audio/jobs/{id}`.
- Workers run inside the app through the group's `Workers` and `kit/service` (HTTP + workers).

## Why
No extra queue infrastructure; safe with several instances.

## Check
`task test:integration` in `attic/audio` (shelved).
