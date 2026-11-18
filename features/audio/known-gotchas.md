# Known gotchas

- Models are downloaded at image build time (`task models` locally); a voice
  whose files are missing is disabled with a warning, not an error.
- Each loaded model takes 100–150 MB; the LRU size (`MNEME_SPEECH_LOADED_MODELS`)
  and the container memory limit (`MNEME_AUDIO_MEMORY`) must fit together.
- `espeak-ng` is GPL and runs as a separate process on purpose; do not link it.
- Ukrainian stress is marked with `+` before a vowel; without it the model
  guesses.
- Jobs that were running when the service stopped are queued again on start.
