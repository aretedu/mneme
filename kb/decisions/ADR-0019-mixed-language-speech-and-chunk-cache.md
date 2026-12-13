---
id: adr-0019-mixed-language-speech-and-chunk-cache
type: adr
title: Mixed-language speech from voice pairs, loudness normalization and a chunk cache
summary: Sentences are split by script and each run is said by a voice of its language (catalog partners); chunks are normalized to -18 LUFS and cached per user, so re-assembly skips the model.
tags: [decision, audio, tts, cache]
related: [audio-service, adr-0015-audio-lessons-only, adr-0016-cpu-tts-piper-sherpa]
sources: [attic/audio/internal/speech/text/segments.go, attic/audio/internal/speech/usecase/chunks.go, attic/audio/internal/speech/sound/sound.go, attic/audio/internal/speech/adapter/out/postgres/chunks.go, attic/audio/internal/speech/catalog/voices.json, attic/audio/README.md]
status: active
confidence: verified
last_verified: 2026-12-01@d4a249d
decision: accepted
---
# ADR-0019: Mixed-language speech, loudness normalization and a chunk cache

Date: 2026-12-01 · Decision: accepted · Deciders: project owner

## Context
Cards mix languages (`apple — яблуко`). One voice per side read the other language wrong: an
English voice sent Cyrillic through espeak-ng `en`, which spells it as character codes; a
Ukrainian voice transliterates Latin. Piper voices also differ in level by up to 14.5 dB
(Микита -36 LUFS, Лада -22 LUFS, measured 2026-12-01). The owner wants lessons edited later
(drop learned cards) without calling the model again. Paid engines are out of scope (owner, 2026-12-01).

## Decision
- `text.Segments` splits a sentence into runs by script (Cyrillic `uk`, Latin `en`); each run is
  said by the base voice or its catalog `partners` voice, else a voice of that language with the
  same gender. Every run without final punctuation gets a period (Piper babbles otherwise).
- Every generated chunk is trimmed, normalized to -18 LUFS (BS.1770, ±20 dB, -1 dBFS ceiling)
  and faded (`usecase.Polish`).
- Normalized chunks are cached per user in Postgres table `chunks`, keyed by sha256 of
  `ChunkVersion`, voice id, model sha256, speaker, speed, noise scale and run text; LRU over
  `MNEME_SPEECH_CACHE_BYTES` (128 MiB), TTL `MNEME_SPEECH_CACHE_TTL` (30 days), deleted with the account.

## Consequences
- A fully cached render takes 2–4 ms per card and no model slot (probe 2026-12-01).
- The chunk cache is internal state, not a file: it is not in drive and not in the library
  quota. ADR-0015 still holds: no per-card speech feature.
- `ChunkVersion` must be bumped when text processing, trimming or loudness changes.
- A word inside a sentence of another language falls in pitch (period); a German word is read
  by an English voice. Accepted for now.

## Alternatives considered
- One multilingual voice: no open CPU model with Ukrainian and a usable license (XTTS-v2,
  F5-TTS, Fish Speech, MMS are non-commercial); paid Azure was declined.
- Comma at the end of inner runs: measured less stable than a period on single words (Norman
  `thorough,` 1.3 s vs `thorough.` 0.8 s).
- Two-pass `loudnorm` on the lesson: impossible with the streamed encoder.
- Cache in drive: would show internal chunks in the library and charge the quota.

## Revisit when
A permissive multilingual or voice-conversion model runs on CPU within the lesson time budget,
or cache storage per user becomes a cost problem.
