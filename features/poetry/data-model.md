# Data model

Database `poetry` (role `poetry`), one migrations table per module.

## poems module

- `folders(id, user_id, parent_id → folders, name ≤ 100, created_at, updated_at)`
- `poems(id, user_id, folder_id → folders, title ≤ 200, author ≤ 200,
  authorship in (own, other), language in (uk, en), source ≤ 500, body,
  voice, first_line, stanzas > 0, lines > 0, version > 0, created_at,
  updated_at)`; index `(user_id, created_at, id)`
- `body` is normalized text: stanzas separated by one blank line, stress as
  U+0301 after the vowel. `voice` is empty, `character:<uuid>` or
  `voice:<id>` (audio's references).

## stress module

- `stress_words(word PK, variants)`: `word` is lowercased, without marks,
  apostrophes unified to `'`; `variants` is `"1;3"` (two readings) or
  `"0,9"` (one reading with two stresses), positions are rune indexes
- `stress_words_load(word, variant)`: unlogged staging table
- `stress_dictionary(id = 1, digest, words, loaded_at)`

## learning module

- `stanza_progress(user_id, poem_id, stanza_key, stage, ease, interval_days,
  repetitions, lapses, due_at, reviewed_at, updated_at)`, PK
  `(user_id, poem_id, stanza_key)`; stage in read, fade1, fade2, letters,
  images, recall, chain, learned
- `learning_log(id, user_id, poem_id, stanza_key, stage, grade 1–4, answered_at)`

## associations module

- `associations(id, user_id, poem_id, line_start ≥ 0, line_end ≥ line_start,
  anchor, detached, drawing jsonb, created_at, updated_at)`
- `anchor` is the line keys of the covered lines joined by `\n`;
  `drawing` is `{width, height, background, strokes: [{color, width, erase?,
  points: [x, y, ...]}]}`

## recordings module

- `recordings(id, user_id, poem_id, stanza_key null, file_id unique,
  content_type, size > 0, duration_ms ≥ 0, created_at)`

There are no foreign keys between modules: poem deletion and account deletion
go through hooks and gRPC.
