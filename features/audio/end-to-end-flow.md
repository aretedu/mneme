# End-to-end flow

## Speak a card side

1. `DocView` speaker button → `POST /api/audio/speech {text, voice, subject:
   "cards/<card>/<side>"}`.
2. speech resolves the voice (`voice:<id>`, `character:<uuid>` or the default
   for the detected language), hashes the request and looks up `clips`.
3. On a miss: Ukrainian text is normalized (numbers to words, stress marks,
   transliteration), English goes through `espeak-ng` to IPA; sherpa-onnx runs
   Piper; ffmpeg encodes Opus and shifts pitch.
4. The clip is stored in drive and in `clips`; a previous clip of the same
   subject is deleted. The web app plays the library URL.

## Voice a whole deck (bundle)

1. Deck settings → audio → `POST /api/audio/bundles {deckId, bundle}` → a
   `jobs` row (`queued`).
2. A worker claims it (`FOR UPDATE SKIP LOCKED`), reads card texts from cards
   `DeckContentService`, stores a clip per side with the speak-button subjects,
   updates progress.

## Render a lesson

1. `POST /api/audio/lessons {deckId, script}`: order (deck, shuffle, reverse),
   limit, passes, gap, default voices, up to 12 steps per card (`say`, `pause`,
   voice, repeat).
2. A worker streams synthesized audio into one ffmpeg encoder (flat memory),
   capped by `MNEME_LESSONS_MAX_DURATION`; the Opus file goes to drive.
3. `GET /api/audio/jobs` shows progress; `DELETE /api/audio/jobs/{id}` cancels
   or removes the job (the file stays in the library).
