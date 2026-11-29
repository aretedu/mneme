# End-to-end flow

## Pick a voice

1. Deck settings → аудіо → a character or voice preview →
   `POST /api/audio/preview {text, voice, params}`.
2. speech resolves the voice (`voice:<id>`, `character:<uuid>` or the default
   for the detected language). Ukrainian text is normalized (numbers to words,
   stress marks, transliteration), English goes through `espeak-ng` to IPA;
   sherpa-onnx runs Piper; ffmpeg encodes Opus. Nothing is stored.

## Render a lesson

1. `POST /api/audio/lessons {deckId, script}`: order (deck, shuffle, reverse),
   limit, passes, gap, default voices, up to 12 steps per card (`say`, `pause`,
   voice, repeat).
2. A worker claims it (`FOR UPDATE SKIP LOCKED`), reads card texts from cards
   `DeckContentService` and streams synthesized audio into one ffmpeg encoder (flat memory),
   capped by `MNEME_LESSONS_MAX_DURATION`; the Opus file goes to drive.
3. `GET /api/audio/jobs` shows progress; `DELETE /api/audio/jobs/{id}` cancels
   or removes the job (the file stays in the library).
