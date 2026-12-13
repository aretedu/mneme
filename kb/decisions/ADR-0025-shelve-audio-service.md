---
id: adr-0025-shelve-audio-service
type: adr
title: The audio service is shelved and leaves the stack
summary: On 2026-12-12 audio left infra and users: no compose service, migrations, gateway route, database, seed characters or delete hook. The audio repo stays untouched for a possible return.
tags: [decision, audio, infra, users]
related: [adr-0015-audio-lessons-only, adr-0016-cpu-tts-piper-sherpa, adr-0019-mixed-language-speech-and-chunk-cache, audio-service, infra-stack, account-deletion-flow]
sources: [infra/compose.yaml, infra/gateway/Caddyfile, infra/postgres/provision.sql, infra/seed/seed.sh, users/internal/app/app.go, users/internal/app/config.go, drive/internal/files/adapter/out/owners/owners.go::Clients.Release]
status: active
confidence: verified
last_verified: 2026-12-12@e70723f
decision: accepted
---
# ADR-0025: The audio service is shelved

Date: 2026-12-12 · Decision: accepted · Deciders: project owner

## Context
Audio lessons need Piper voices, sherpa-onnx, espeak-ng and ffmpeg in a 1.5 GB image, a
1.5 GiB memory limit, model loading and unloading, mixed-language chunking and a chunk cache
(ADR-0016, ADR-0019). Lessons are rare, and the owner judged the logic too complex for what it gives.

## Decision
- infra drops the `audio` service, its `audio-speech-migrate` and `audio-lessons-migrate` jobs,
  the `/api/audio/*` route, the `audio` database and role in provisioning and init, the
  `MNEME_AUDIO_*` settings, `task migrate:audio`, `task psql:audio`, seed characters and the
  `mneme-audio` ruleset entry.
- drive no longer lists `audio` in `MNEME_OWNERS_GRPC_TARGETS`.
- users drops `MNEME_AUDIO_*`, the audio connection and the audio delete hook.
- The `audio` repo and the audio protos in contracts stay as they are; nothing is deleted.

## Consequences
- The deployable services are users, cards, drive, poetry, assistant and billing, plus the gateway.
- Old volumes keep the `audio` database; provisioning just stops creating it.
- A drive file with service `audio` cannot be deleted from the library: `Clients.Release` fails
  with "no owner service configured". The local stack had no such files on 2026-12-12.
- The web still has AudioPanel, character and voice views calling `/api/audio/*`, which now 404;
  they need their own removal.

## Alternatives considered
- Keep audio running but hidden: it still costs memory, build time and upkeep.

## Revisit when
Lessons are wanted again and a simpler engine exists, for example one model for all languages
without espeak-ng and chunk caching.
