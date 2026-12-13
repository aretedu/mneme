## mneme-poetry

Learning poetry by heart in mneme: poems with stress marks, a staged learning
path per stanza with spaced repetition, hand-drawn associations for lines and
the user's own recordings. Shared Go code comes from [mneme-kit](../kit),
contracts from [mneme-contracts](../contracts), files are stored in
[mneme-drive](../drive) and spoken text comes from [mneme-audio](../audio)
(the web app calls it directly). The stack runs from [mneme-infra](../infra).

## modules

The modules never import each other; `internal/app` wires them through small
ports and hooks. All of them share the `poetry` database, each with its own
migrations table.

| module | what |
| --- | --- |
| `poems` | poems and nested folders (up to 6 levels), the only owner of the text |
| `stress` | the Ukrainian stress dictionary: loading, lookup, automatic marks |
| `learning` | per-stanza progress, the learning stages, SM-2 reviews, the answer log |
| `associations` | vector drawings attached to a line or a range of lines |
| `recordings` | the user's own readings, stored in drive |

`internal/verse` is a pure package used by all of them: it normalizes text,
splits it into stanzas, lines and words and builds the keys that survive edits.

## text

A poem is stored as normalized text: stanzas are separated by one blank line,
spaces are collapsed, `+` before a vowel becomes a combining acute accent
(U+0301) after it, precomposed Latin vowels with an acute are decomposed and
decomposed `й`/`ї` are composed. Stress marks live inside the text, so they
move with every edit and need no separate table.

- line key: the words of a line, lowercased, without stress marks and
  punctuation; used to re-anchor drawings
- stanza key: the first 16 bytes of the sha256 of the stanza's line keys, in
  hex; learning progress and recordings refer to stanzas by this key, so
  fixing punctuation or a stress mark keeps the progress, while changing a
  word restarts that stanza; a repeated refrain shares one progress
- optimistic locking: every update carries `version`; a stale one is `409`

## stress

The dictionary is
[lang-uk/ukrainian-word-stress-dictionary](https://github.com/lang-uk/ukrainian-word-stress-dictionary)
(based on «Словники України» of the Ukrainian Language and Information Fund),
2.9 million word forms. Its repository has no license file: check the terms
before running this in production. `task dictionary` and the image download
it from a pinned commit and check its sha256; the service gets the path in
`MNEME_STRESS_DICTIONARY_PATH` (plain or `.gz`).

On start a worker hashes the file and, when the hash differs from the loaded
one, copies single words with their stress positions into `stress_words_load`
and replaces `stress_words` in one transaction (about 20 s, 270 MB in
Postgres). An advisory lock keeps two instances from loading at once; readers
keep using the old rows until the commit. Without a path the service starts
and relies on marks typed by users.

Automatic stress (`autoStress` on create and update, or `POST
/api/poetry/stress/analyze`) only touches Ukrainian words that have no mark
and more than one vowel: one dictionary variant is applied, several variants
(`за́мок`/`замо́к`) and unknown words are reported back for the user to choose.

## learning

Each stanza goes through stages; the client shows a different exercise for
each one and the user grades themselves (`again`, `hard`, `good`, `easy`):

| stage | exercise |
| --- | --- |
| `read` | read and listen |
| `fade1`, `fade2` | about 35 % and 70 % of the words are hidden (stable per stanza) |
| `letters` | only first letters |
| `images` | lines with drawings are replaced by the drawings; skipped without drawings |
| `recall` | from memory, with line hints |
| `chain` | the previous stanza and this one together; skipped for the first stanza |
| `learned` | reviews scheduled with SM-2 |

`good` moves one stage forward, `easy` two, `hard` stays, `again` goes one
back. A learned stanza is first reviewed the next day; a failed review sends
it back to `letters`. The next step is a due review first, otherwise the first
stanza that is not learned yet. An answer names the stage it was shown for and
is refused with `409` when the progress has moved on (double submit, another
tab). Answers are serialized per poem with an advisory lock.

There is no microphone check: recognising speech on the server is too heavy
and paid speech-to-text too expensive for now, so learning trusts the user.

## associations

A drawing is JSON: canvas size (64–1024 px), background and up to 400 strokes
of `#rrggbb` color, width and `x,y` points (40 000 points in total); erasing
is a stroke in the background color. Drawings are rendered as SVG, no image
files are stored. An association covers 1–8 lines and remembers their line
keys; after a text edit it moves to the nearest place where the same lines
are, or is marked `detached` for the user to re-attach.

## recordings

`POST /api/poetry/poems/{id}/recordings?durationMs=&stanzaKey=` takes the raw
body (`audio/webm` or `audio/ogg`, checked by magic bytes, up to 10 MiB) and
stores it in drive as service `poetry`, so it counts against the library
quota. Deleting a file in the library releases the recording through
`FileOwnerService/ReleaseFiles`.

## http

| method | path | notes |
| --- | --- | --- |
| GET, POST | `/api/poetry/poems` | list (without text) and create |
| GET, PUT, DELETE | `/api/poetry/poems/{id}` | PUT needs the full poem and `version` |
| PUT | `/api/poetry/poems/{id}/folder` | move |
| GET, POST | `/api/poetry/folders` | |
| PUT, DELETE | `/api/poetry/folders/{id}` | only empty folders can be deleted (`409`) |
| GET | `/api/poetry/stress/status` | dictionary state |
| POST | `/api/poetry/stress/analyze` | text with marks applied and the words left to the user |
| POST | `/api/poetry/stress/lookup` | variants for up to 500 words |
| GET | `/api/poetry/learning` | progress per poem |
| GET, DELETE | `/api/poetry/poems/{id}/learning` | stanzas, next step; DELETE resets |
| POST | `/api/poetry/poems/{id}/learning/answers` | `{stanzaKey, mode, grade}` |
| GET, POST | `/api/poetry/poems/{id}/associations` | |
| PUT, DELETE | `/api/poetry/associations/{id}` | |
| GET, POST | `/api/poetry/poems/{id}/recordings` | |
| DELETE | `/api/poetry/recordings/{id}` | |

gRPC: `mneme.poetry.v1.UserDataService/DeleteUserData` (called by users) and
`mneme.drive.v1.FileOwnerService/ReleaseFiles` (called by drive).

## configuration

| variable | default |
| --- | --- |
| `MNEME_POEMS_DATABASE_URL` | required |
| `MNEME_STRESS_DATABASE_URL` | required |
| `MNEME_LEARNING_DATABASE_URL` | required |
| `MNEME_ASSOCIATIONS_DATABASE_URL` | required |
| `MNEME_RECORDINGS_DATABASE_URL` | required |
| `MNEME_STRESS_DICTIONARY_PATH` | empty (no automatic stress); `/data/stress.txt.gz` in the image |
| `MNEME_RECORDINGS_MAX_BYTES` | `10485760` |
| `MNEME_DRIVE_GRPC_TARGET` | required, e.g. `drive:9090` |
| `MNEME_DRIVE_TIMEOUT` | `30s` |
| `MNEME_HTTP_READ_TIMEOUT`, `MNEME_HTTP_WRITE_TIMEOUT` | `60s` |

Plus the common `MNEME_HTTP_*`, `MNEME_GRPC_*`, `MNEME_LOG_*`,
`MNEME_TELEMETRY_*` and `MNEME_AUTH_USER_ID_HEADER` from mneme-kit.

## development

```
task dictionary         # download the stress dictionary into ./data
task run                # needs the infra stack (postgres, drive)
task test
task test:integration   # Postgres tests, MNEME_POETRY_TEST_DATABASE_URL
task generate           # sqlc and mockery
task lint
```

## not done yet

- intonation sheets (pauses, emphasis, pitch per word or line) on top of the
  speech engine
- checking recitation with a microphone
- voice cloning for one's own avatar (planned in audio)
- import and export, MCP tools and the AI lock for poems
- a public catalog: deliberately left out, it would mostly publish other
  people's poems
