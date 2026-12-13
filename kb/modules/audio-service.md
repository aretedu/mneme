---
id: audio-service
type: module
title: audio service
summary: CPU speech synthesis (Piper via sherpa-onnx, espeak-ng for English IPA, ffmpeg Opus), voice characters, previews and audio lesson jobs stored in drive. Lessons only.
tags: [module, audio, tts, jobs]
related: [adr-0025-shelve-audio-service, adr-0015-audio-lessons-only, adr-0016-cpu-tts-piper-sherpa, adr-0019-mixed-language-speech-and-chunk-cache, background-jobs, drive-group]
sources: [attic/audio/README.md, attic/audio/internal/lessons/usecase/service.go, attic/audio/internal/speech/adapter/out/sherpa/engine.go, attic/audio/internal/speech, attic/audio/internal/lessons, attic/audio/internal/lessons/adapter/out/postgres/queries/jobs.sql, attic/audio/internal/speech/catalog/voices.json]
status: deprecated
confidence: verified
last_verified: 2026-12-01@d4a249d
---
# audio service

Shelved on 2026-12-12: not in infra, not called by users ([ADR-0025](../decisions/ADR-0025-shelve-audio-service.md)). The card below describes the repo as it was left.

Responsibility: turning text into speech for lessons and previews. Modules `speech` (voices,
characters, synthesis) and `lessons` (scripts, jobs). Voices, licenses, routes, config: `attic/audio/README.md`.

## Depends on / used by
- Reads deck text from cards `DeckContentService`; stores lesson files in drive (service `audio`).
- Web calls `/api/audio/*` (AudioPanel for lessons and characters, poem speech).

## Invariants
- No per-card speech feature; the only files are lessons ([ADR-0015](../decisions/ADR-0015-audio-lessons-only.md)).
  Normalized speech chunks are cached per user in table `chunks` (LRU 128 MiB, TTL 30 days,
  deleted with the account), see [ADR-0019](../decisions/ADR-0019-mixed-language-speech-and-chunk-cache.md).
- Each run of one script in a sentence is said by a voice of its language (catalog `partners`);
  every chunk is normalized to -18 LUFS. Bump `ChunkVersion` when processing changes.
- Jobs are claimed with `FOR UPDATE SKIP LOCKED`; jobs running at shutdown are queued again on start.
- Lesson audio is streamed into the encoder (flat memory), capped by `MNEME_LESSONS_MAX_DURATION` (60m).
- A finished lesson records the cards it said (`jobs.cards`, id + front); `POST /api/audio/lessons/{id}/rebuild`
  queues a new lesson without excluded cards via `script.cards`, re-assembled from the chunk cache
  (`lessons/usecase/service.go::Rebuild`). Lessons from before 2026-12-01 have no card list (409).
- A model slot is taken only on a cache miss. Busy synthesizer: wait up to `MNEME_SPEECH_QUEUE_WAIT` (10s), then 429. Full library: 507.
- Ukrainian stress: `+` before a vowel; English goes through espeak-ng IPA in a separate process (GPL boundary).
- Models load on the first request and are all released after `MNEME_SPEECH_IDLE_UNLOAD` (5m) without
  synthesis (`sherpa/engine.go::UnloadIdle`, `malloc_trim` after destroy); a generation in flight blocks
  unloading. Measured 2026-11-30: idle 18 MB, two voices loaded 313 MB, after the idle window 48 MB.
- Model memory: ~100–150 MB per loaded model; `MNEME_SPEECH_LOADED_MODELS` × that must fit `MNEME_AUDIO_MEMORY` (1.5 GB).
- Voices with NC or research-only licenses are not used; voices without model files are disabled with a warning.

## Status
Idle unload (variant A of `docs/features/audio/quality-upgrade/on-demand-worker.md`) done 2026-11-30.
Engine candidates (blind test `docs/features/audio/quality-upgrade/listening-test.md`, not scored yet):
HolosTTS INT8 (RTF 0.24, 1.1 GB), Kokoro for English (0.59, 0.6 GB), mova-tts (2.7–3.5, 3.7 GB on the
Ryzen 7 5700U, added 2026-11-30). No permissive 4–8 GB Ukrainian model runs well on CPU (VoxCPM2 is GPU-oriented, Ukrainian WER 6.3 %).
Image is large (~1.5 GB with ffmpeg). Voice cloning modelled, not enabled. Quality upgrade is the
next candidate (see ADR-0016 "Revisit when"); untracked `docs/features/audio/quality-upgrade/` exists.
