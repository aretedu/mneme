# Data model

Database `audio`.

- `characters(id, owner_id, name 1..60, voice_id, speed 0.5..2, pitch -6..6,
  pause 0..3, expressiveness 0..1, sample_file_id, consent_at, created_at,
  updated_at, public, published_at, copies, origin_character_id, origin_author_id)`
- `jobs(id, owner_id, kind lesson, deck_id, title, config jsonb, status
  queued|running|done|failed|canceled, progress 0..100, file_id,
  duration_ms, error, created_at, updated_at, started_at, finished_at,
  cards jsonb)`: `config` is the script (with optional `cards` ids); `cards`
  is what a finished lesson said, `[{id, front}]`

- `chunks(owner_id, key sha256 hex, rate, samples, data bytea, size_bytes,
  created_at, used_at)`, primary key `(owner_id, key)`: normalized speech
  chunks as deflated 16-bit PCM; least recently used chunks are evicted over
  `MNEME_SPEECH_CACHE_BYTES` per user, unused ones expire after
  `MNEME_SPEECH_CACHE_TTL`, all are deleted with the account.

Expressiveness is snapped to three levels because a loaded model fixes its
noise scale.
