---
id: adr-0026-shelve-poetry-and-clean-audio-traces
type: adr
title: Poetry is shelved too, and live code and docs forget audio and poetry
summary: On 2026-12-12 poetry left infra and users like audio; web, cards, docs and READMEs dropped every audio and poetry trace. Both repos and their protos stay for a return.
tags: [decision, poetry, audio, infra, web, docs]
related: [adr-0025-shelve-audio-service, adr-0017-poetry-scope-cuts, poetry-service, audio-service, system-overview, account-deletion-flow, web-app]
sources: [infra/compose.yaml, users/internal/app/app.go, cards/internal/app/app.go, cards/internal/plugins/domain/schema.go::Hooks, web/src/lib/route.ts, web/src/lib/api.ts, docs/README.md, contracts/README.md]
status: active
confidence: verified
last_verified: 2026-12-12@7677732
decision: accepted
---
# ADR-0026: Poetry is shelved too, and live code forgets both

Date: 2026-12-12 · Decision: accepted · Deciders: project owner

## Context
Poetry was hidden in the UI since 2026-11-29 but still ran a container, five migrate jobs, a
database and a delete hook. After audio was shelved (ADR-0025) the web, cards and docs still carried
lesson panels, character views, poem pages, spoken-text hooks and feature docs for both. The owner
plans to bring both back some day, so their own repos must stay, while everything live stops
paying for them.

## Decision
- infra drops the `poetry` service, its five migrate jobs, `/api/poetry/*`, the `poetry` database
  in provisioning and init, `task psql:poetry`, the `mneme-poetry` ruleset entry and `poetry` in
  drive `MNEME_OWNERS_GRPC_TARGETS`.
- users drops `MNEME_POETRY_*`, the poetry connection and the poetry delete hook.
- cards drops `DeckContentService` (served only for audio), `content.Spoken`, the `Spoken`
  plugin hook and `cards.Module.Spoken`. The math `speak` parameter stays in the deck format so
  older decks remain valid; nothing reads it.
- web drops AudioPanel, characters in the registry and the library, the deck «аудіо» section,
  every poem page and component, `lib/poetry`, `lib/voices`, `lib/voiceLanguage`, the `audio` and
  `poetry` API clients, spoken-text helpers, unused icons and their CSS. Old `/poems` links go home;
  «Вірші» stays on the home page as «незабаром».
- docs deletes `features/audio` and `features/poetry` and every reference; READMEs of drive,
  assistant SKILL.md, contracts and web follow.
- Kept: the `audio` and `poetry` repos, the `mneme.audio.v1`, `mneme.poetry.v1` and
  `mneme.cards.v1.DeckContentService` protos, the drive audio content types (generic file kinds)
  and the `audio`/`poetry` entries in `go.work`.

## Consequences
- Deployed: users, cards, drive, assistant, billing and the gateway.
- Bringing either back means restoring infra and users from git history (commits of 2026-12-12)
  and, for audio, `DeckContentService` and the spoken hooks in cards.
- Old volumes keep the `audio` and `poetry` databases; drive files with service `poetry` or `audio`
  cannot be deleted from the library (no owner configured). The local stack had none on 2026-12-12.

## Alternatives considered
- Compose profiles for shelved services: still leaves web, cards and docs carrying both features.

## Revisit when
The owner wants poems or lessons back.
