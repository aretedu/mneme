---
id: poetry-service
type: module
title: poetry service
summary: Poems with inline stress marks, Ukrainian stress dictionary in Postgres, staged per-stanza learning with SM-2, line-anchored drawings, own recordings in drive. Hidden in the UI since 2026-11-29.
tags: [module, poetry, learning]
related: [adr-0026-shelve-poetry-and-clean-audio-traces, adr-0017-poetry-scope-cuts, stress-dictionary-license, drive-group]
sources: [attic/poetry/README.md, attic/poetry/internal/verse, attic/poetry/internal/app/app.go, attic/poetry/internal/learning/adapter/out/postgres/queries/progress.sql, attic/poetry/internal/stress/adapter/out/postgres/queries/stress.sql]
status: deprecated
confidence: verified
last_verified: 2026-11-30@6ed5349
---
# poetry service

Shelved on 2026-12-12: not in infra, not called by users, no web pages ([ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)). The card below describes the repo as it was left.

Responsibility: learning poems by heart. Modules `poems`, `stress`, `learning`, `associations`,
`recordings`; pure package `verse` (normalization, stanza/line split, keys). One database `poetry`,
one migrations table per module. Details: `attic/poetry/README.md`, `docs/features/poetry`.

## Invariants
- Text is normalized; stress is U+0301 inside the text (typed as `+` before a vowel), no separate table.
- Stanza key = first 16 bytes of sha256 of the line keys: punctuation and stress edits keep progress,
  a changed word restarts that stanza, a repeated refrain shares progress.
- Poem updates carry `version` (409 when stale); learning answers name their stage (409 when progress moved).
- Answers are serialized per poem with `pg_advisory_xact_lock(hashtextextended(poem_id))` (`progress.sql`).
- Dictionary load: `pg_try_advisory_xact_lock(7712001)` so one instance loads; replaced in one transaction.
- Poem delete hooks (`app.go`): recordings, associations, learning `PoemDeleted`.
- Line indexes are global (blank lines not counted); the web must count the same way.

## Status
Committed 2026-11-19 (6ed5349). Web routes exist but the section shows as «незабаром» and poem routes
go home (2026-11-29). Listening calls audio `POST /api/audio/preview` per stanza: no file is stored (speech chunks are cached per user, ADR-0019) and a
stanza over 300 characters (`MNEME_SPEECH_MAX_PREVIEW_RUNES`) fails to play (`web/src/components/PoemSpeech.tsx`). Not done: intonation, microphone, cloning, import/export, MCP, AI lock.
