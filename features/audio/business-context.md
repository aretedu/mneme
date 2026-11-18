# Business context

- Hearing a word or a sentence is part of learning languages; reading aloud
  helps with any subject.
- Synthesis runs on our own CPU with permissively licensed models (CC0,
  public domain, CC BY): no per-request cost, no data sent to third parties.
  Models with non-commercial licenses are deliberately excluded.
- Audio is Opus at 24 kbit/s: small enough that a whole lesson fits the
  128 MiB library comfortably. All audio counts against the library quota and
  can be deleted there.
- Speaking the same text with the same voice again is free: clips are cached
  by a hash of text, voice and parameters; a subject (for example a card side)
  keeps one current clip.
- Characters let users pick a voice once (for example a calm slow teacher)
  and reuse it; publishing them shares the preset, not recordings.
