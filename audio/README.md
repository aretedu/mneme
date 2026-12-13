## mneme-audio

Speech for mneme: audio lessons rendered from a deck and a script, plus voice
characters and short previews to choose them. Synthesis runs on the CPU with open
models; files are Opus and live in [mneme-drive](../drive), so they count
against the user's library quota and can be deleted from the library. Shared Go
code comes from [mneme-kit](../kit), contracts from
[mneme-contracts](../contracts); the stack runs from [mneme-infra](../infra).

## voices

| id | language | model | license |
| --- | --- | --- | --- |
| `uk-lada`, `uk-mykyta`, `uk-tetiana` | Ukrainian | Piper `ukrainian_tts` medium, 3 speakers | CC0 |
| `en-kristin`, `en-norman` | English (US) | Piper medium | public domain |
| `en-joe` | English (US) | Piper medium | CC0 |
| `en-alba` | English (GB) | Piper medium | CC BY 4.0, credit the University of Edinburgh dataset |

The catalog with archive URLs and sha256 sums is
`internal/speech/catalog/voices.json`; `task models` downloads and verifies
the archives, the image does the same at build time. Voices whose model files
are missing are disabled with a warning. Voices with NC or research-only
licenses (Piper `lessac`, `hfc_*`, `ryan`) are deliberately not used.

How synthesis works:

- inference: [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) C API over cgo
  (the shared libraries come with `sherpa-onnx-go-linux`); one model instance
  per voice model and expressiveness level, kept in an LRU
  (`MNEME_SPEECH_LOADED_MODELS`), each guarded by a mutex
- models load on demand: nothing is loaded at start, the first preview or
  lesson that needs a voice loads it (about 1 s for Piper), and after
  `MNEME_SPEECH_IDLE_UNLOAD` (5 minutes) without synthesis every model is
  released and the freed heap is returned to the system, so an idle service
  holds about 50 MB; a regeneration inside the window starts at once
- mixed languages: every sentence is split into runs by script (Cyrillic is
  Ukrainian, Latin is English; digits and brackets go with the word they
  belong to), and each run is said by a voice of its language. The voice of
  the other language is the base voice's partner from the catalog
  (`partners`, for example Лада speaks English as Kristin), otherwise the
  first voice of that language with the same gender. A run without its own
  final punctuation gets a period, because Piper babbles on a bare word
  (Kristin took 2.97 s for `thorough` and 0.86 s for `thorough.`); a comma
  was measured as less stable than a period on single words. Runs of one
  sentence are joined with 0.12 s of silence, sentences with the character's
  pause
- Ukrainian voices read letters: text is lowercased, numbers become words,
  `+` before a vowel puts the stress there (`з+амок` / `зам+ок`), Latin left
  inside a Ukrainian run is transliterated, unknown symbols are dropped
- English voices read IPA from `espeak-ng`, run as a separate process per
  clause (GPL stays outside the binary); punctuation is kept as Piper expects
- `[pause 1.5]`, `[pause 300ms]` or `[пауза 2]` in the text insert silence;
  sentences are separated by the character's pause
- every generated chunk is trimmed to 50 ms of silence before and 80 ms after
  the speech (threshold 45 dB under the chunk's peak), normalized to
  -18 LUFS (ITU-R BS.1770 K-weighting and gating, gain limited to ±20 dB and
  by a -1 dBFS peak ceiling) and faded in and out over 5 ms. Raw Piper voices
  differ by up to 14.5 dB (Микита -36 LUFS, Лада -22 LUFS); after
  normalization the chunks of one lesson stay within about 2 dB
- chunk cache: every normalized chunk is stored per user in the `chunks`
  table (16-bit PCM, deflate) under a sha256 key of the cache version, voice
  id, model sha256, speaker, speed, noise scale and the run's text. A render
  whose chunks are all cached never touches the model (measured 2–4 ms per
  card instead of 0.2–2.7 s), so a lesson rebuilt from the same cards, or
  from fewer of them, is only re-assembled. Pitch is applied after assembly
  and is not part of the key. Each user keeps at most
  `MNEME_SPEECH_CACHE_BYTES` (least recently used chunks go first), chunks
  unused for `MNEME_SPEECH_CACHE_TTL` are deleted, and the cache is cleared
  with the account. A failing cache is logged and synthesis goes on.
  Bump `ChunkVersion` in `internal/speech/usecase/chunks.go` whenever text
  processing, trimming or normalization changes what a chunk sounds like
- encoding and pitch shift: `ffmpeg` (`libopus`, 24 kbit/s voip, 48 kHz)

## characters

A character is a preset: base voice, speed (0.5–2), pitch (±6 semitones),
pause between sentences (0–3 s) and expressiveness (0–1, snapped to calm,
neutral and lively because VITS fixes its noise scale per loaded model). The
table already has `sample_file_id` and `consent_at` for voice cloning, which
needs a cloning engine (sherpa-onnx also runs ZipVoice and Pocket TTS) and is
not enabled.

## lessons

Audio lessons are the only audio a user keeps as files; there is no per-card
speech feature. The chunk cache is internal and never shown as a file.

- `POST /api/audio/preview` returns audio without storing it (≤ 300 characters),
  used to pick a voice or a character.
- `POST /api/audio/lessons` renders one Opus file from a script: card order
  (`deck`, `shuffle`, `reverse`), limit, passes, gap between cards, default
  front and back voices and up to 12 steps per card
  (`{"say":"front"}`, `{"pause":2}`, each with an optional voice and repeat).
  Audio is streamed into the encoder, so memory stays flat; a lesson is capped
  by `MNEME_LESSONS_MAX_DURATION`.
- A script may list `cards` (card ids, up to `MNEME_LESSONS_MAX_CARDS`): only
  those cards are said, in that order, before `order` and `limit` apply; ids
  no longer in the deck are skipped. A finished lesson records the cards it
  said (`cards`: id and the front text, up to 120 characters).
- `POST /api/audio/lessons/{id}/rebuild {"exclude":[cardId...]}` queues a new
  lesson from a finished one without the excluded cards: same deck, steps,
  voices and title, the recorded cards in their recorded order (a shuffled
  lesson keeps its order). Cards whose text did not change come from the
  chunk cache, so the model is not called for them. The old lesson and its
  file stay. A lesson made before 2026-12-01 has no card list and answers
  `409`; removing every card is `422`.
- Jobs live in Postgres, workers claim them with `FOR UPDATE SKIP LOCKED`,
  report progress, and jobs that were running when the service stopped are
  queued again on start. `DELETE /api/audio/jobs/{id}` cancels a job or
  removes a finished one; the file stays in the library.

Card texts come from cards over gRPC (`mneme.cards.v1.DeckContentService`).
Drive calls `mneme.drive.v1.FileOwnerService/ReleaseFiles` when a user deletes
an audio file in the library; users calls `mneme.audio.v1.UserDataService`
when an account is deleted.

## http (via gateway, `X-User-ID`)

| route | what |
| --- | --- |
| `GET /api/audio/voices` | installed voices and the default voice per language |
| `GET/POST /api/audio/characters`, `PUT/DELETE /api/audio/characters/{id}` | characters |
| `PUT /api/audio/characters/{id}/public` | `{"public":bool}`: publish in the registry |
| `GET /api/audio/registry/characters?q=&limit=&offset=` | public characters with their author |
| `POST /api/audio/registry/characters/{id}/copy` | copy to the caller, credit keeps the first author |
| `POST /api/audio/preview` | `{"text","voice","params"}` → `audio/ogg` |
| `POST /api/audio/lessons` | `{"deckId","script":{...}}` → job |
| `POST /api/audio/lessons/{id}/rebuild` | `{"exclude":[cardId]}` → new job without those cards |
| `GET /api/audio/jobs`, `GET/DELETE /api/audio/jobs/{id}` | jobs |

`voice` is `voice:<id>`, `character:<uuid>` or empty (the default voice of the
detected language). A full library is `507`, a busy synthesizer `429`.

## config

| env | default |
| --- | --- |
| `MNEME_SPEECH_DATABASE_URL`, `MNEME_LESSONS_DATABASE_URL` | required |
| `MNEME_SPEECH_MODELS_DIR` | `/models` |
| `MNEME_SPEECH_THREADS` / `_LOADED_MODELS` / `_CONCURRENCY` | `2` / `4` / `2` |
| `MNEME_SPEECH_QUEUE_WAIT` | `10s`, then `429` |
| `MNEME_SPEECH_IDLE_UNLOAD` | `5m`; `0` keeps models loaded until the LRU evicts them |
| `MNEME_SPEECH_MAX_TEXT_RUNES` / `_MAX_PREVIEW_RUNES` / `_MAX_CHARACTERS` | `2000` / `300` / `50` |
| `MNEME_SPEECH_ESPEAK_PATH` / `_FFMPEG_PATH` / `_OPUS_BITRATE` | `espeak-ng` / `ffmpeg` / `24k` |
| `MNEME_SPEECH_CACHE_BYTES` / `_CACHE_TTL` | `134217728` (128 MiB per user; `0` turns the cache off) / `720h` |
| `MNEME_LESSONS_WORKERS` / `_MAX_ACTIVE` / `_MAX_CARDS` / `_MAX_DURATION` | `1` / `3` per user / `300` / `60m` |
| `MNEME_DRIVE_GRPC_TARGET`, `MNEME_CARDS_GRPC_TARGET` | required |
| `MNEME_LOG_*`, `MNEME_HTTP_*`, `MNEME_GRPC_*`, `MNEME_TELEMETRY_*`, `MNEME_AUTH_USER_ID_HEADER` | as in the other services |

Memory: a loaded Piper medium model takes about 100–150 MB; the compose
service is limited to 1.5 GB by default (`MNEME_AUDIO_MEMORY`).

## development

```
task models             # once
task test / task test:race / task lint
task test:integration   # postgres + real models
task generate           # sqlc + mockery
task run
```
