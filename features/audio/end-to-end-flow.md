# End-to-end flow

## Pick a voice

1. Deck settings → аудіо → a character or voice preview →
   `POST /api/audio/preview {text, voice, params}`.
2. speech resolves the voice (`voice:<id>`, `character:<uuid>` or the default
   for the detected language), splits every sentence into Ukrainian and
   English runs by script and gives each run a voice of its language (the
   base voice or its catalog partner). For each run it looks up the user's
   chunk cache; on a miss Ukrainian text is normalized (numbers to words,
   stress marks), English goes through `espeak-ng` to IPA, sherpa-onnx runs
   Piper, and the chunk is trimmed, normalized to -18 LUFS and cached.
   Chunks are joined with silences; ffmpeg shifts pitch and encodes Opus.
   The preview itself is not stored.

## Render a lesson

1. `POST /api/audio/lessons {deckId, script}`: order (deck, shuffle, reverse),
   limit, passes, gap, default voices, up to 12 steps per card (`say`, `pause`,
   voice, repeat).
2. A worker claims it (`FOR UPDATE SKIP LOCKED`), reads card texts from cards
   `DeckContentService` and streams synthesized audio into one ffmpeg encoder (flat memory),
   rendering each side as in a preview, so cached chunks are re-assembled
   without the model,
   capped by `MNEME_LESSONS_MAX_DURATION`; the Opus file goes to drive.
3. `GET /api/audio/jobs` shows progress; `DELETE /api/audio/jobs/{id}` cancels
   or removes the job (the file stays in the library). A finished job lists
   the cards it said (id and front text).

## Remove learned cards from a lesson

1. Deck settings → аудіо → a finished lesson → «прибрати картки»: the lesson's
   cards with checkboxes → «перезібрати без N карток».
2. `POST /api/audio/lessons/{id}/rebuild {exclude}` queues a new lesson with
   the same script and `script.cards` set to the remaining cards in the
   recorded order.
3. The worker renders it as usual; every unchanged card side comes from the
   chunk cache, so only assembly and encoding run. The old lesson stays.
