# Known gotchas

- Models are downloaded at image build time (`task models` locally); a voice
  whose files are missing is disabled with a warning, not an error.
- Models are loaded by the first request that needs them and released after
  `MNEME_SPEECH_IDLE_UNLOAD` (5 minutes) without synthesis; the first preview
  after a quiet period pays about 1 s of loading.
- Each loaded model takes 100–150 MB; the LRU size (`MNEME_SPEECH_LOADED_MODELS`)
  and the container memory limit (`MNEME_AUDIO_MEMORY`) must fit together.
- `espeak-ng` is GPL and runs as a separate process on purpose; do not link it.
- Ukrainian stress is marked with `+` before a vowel; without it the model
  guesses.
- A chunk's cache key covers the voice, model sha256, speed, expressiveness
  and the run's text, not the code that processes it: bump `ChunkVersion` in
  `internal/speech/usecase/chunks.go` when text normalization, trimming or
  loudness changes, or users keep hearing old chunks until they expire.
- Piper babbles on a run without final punctuation; every run is given a
  period, so a word inside a sentence of another language falls in pitch.
- Script decides the language: Latin is always English and Cyrillic always
  Ukrainian, so a German word is read by an English voice.
- Jobs that were running when the service stopped are queued again on start.
