## mneme-audio

Speech for mneme: a speak button for flash cards, whole-deck audio bundles and
audio lessons rendered from a script. Synthesis runs on the CPU with open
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
- Ukrainian voices read letters: text is lowercased, numbers become words,
  `+` before a vowel puts the stress there (`з+амок` / `зам+ок`), Latin is
  transliterated, unknown symbols are dropped
- English voices read IPA from `espeak-ng`, run as a separate process per
  clause (GPL stays outside the binary); punctuation is kept as Piper expects
- `[pause 1.5]`, `[pause 300ms]` or `[пауза 2]` in the text insert silence;
  sentences are separated by the character's pause
- encoding and pitch shift: `ffmpeg` (`libopus`, 24 kbit/s voip, 48 kHz)

## characters

A character is a preset: base voice, speed (0.5–2), pitch (±6 semitones),
pause between sentences (0–3 s) and expressiveness (0–1, snapped to calm,
neutral and lively because VITS fixes its noise scale per loaded model). The
table already has `sample_file_id` and `consent_at` for voice cloning, which
needs a cloning engine (sherpa-onnx also runs ZipVoice and Pocket TTS) and is
not enabled.

## clips, bundles and lessons

- `POST /api/audio/speech` stores a clip keyed by the hash of text, voice and
  parameters, so the same request is answered from the library. A `subject`
  (for example `cards/<card>/front`) keeps one clip per subject: a new text
  replaces and deletes the old file.
- `POST /api/audio/preview` returns audio without storing it (≤ 300 characters).
- `POST /api/audio/bundles` is a background job that stores a clip for every
  side of every card of a deck, with the same subjects the speak button uses.
- `POST /api/audio/lessons` renders one Opus file from a script: card order
  (`deck`, `shuffle`, `reverse`), limit, passes, gap between cards, default
  front and back voices and up to 12 steps per card
  (`{"say":"front"}`, `{"pause":2}`, each with an optional voice and repeat).
  Audio is streamed into the encoder, so memory stays flat; a lesson is capped
  by `MNEME_LESSONS_MAX_DURATION`.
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
| `POST /api/audio/speech` | `{"text","voice","params","subject"}` → stored clip and its library URL |
| `POST /api/audio/preview` | same body → `audio/ogg` |
| `POST /api/audio/bundles` | `{"deckId","bundle":{"front","back","sides"}}` → job |
| `POST /api/audio/lessons` | `{"deckId","script":{...}}` → job |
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
| `MNEME_SPEECH_MAX_TEXT_RUNES` / `_MAX_PREVIEW_RUNES` / `_MAX_CHARACTERS` | `2000` / `300` / `50` |
| `MNEME_SPEECH_ESPEAK_PATH` / `_FFMPEG_PATH` / `_OPUS_BITRATE` | `espeak-ng` / `ffmpeg` / `24k` |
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
