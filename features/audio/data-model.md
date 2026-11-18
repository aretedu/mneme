# Data model

Database `audio`.

- `characters(id, owner_id, name 1..60, voice_id, speed 0.5..2, pitch -6..6,
  pause 0..3, expressiveness 0..1, sample_file_id, consent_at, created_at,
  updated_at, public, published_at, copies, origin_character_id, origin_author_id)`
- `clips(id, owner_id, hash (64 hex), file_id unique, subject, voice_id, text,
  duration_ms, size_bytes, created_at)`
- `jobs(id, owner_id, kind lesson|bundle, deck_id, title, config jsonb, status
  queued|running|done|failed|canceled, progress 0..100, file_id, clips,
  duration_ms, error, created_at, updated_at, started_at, finished_at)`

Expressiveness is snapped to three levels because a loaded model fixes its
noise scale.
