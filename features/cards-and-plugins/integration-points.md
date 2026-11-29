# Integration points

| with | how |
| --- | --- |
| library (drive) | `drive/client` upload, open, copy, delete; drive asks cards to release files via `FileOwnerService` |
| review | review reads cards through the app bridge; card deletion forgets review state |
| registry | `CopyDeck` copies cards and photo files to the new owner |
| deck-document | `CreateMany` and `ApplyDeck` are the write paths for import and the JSON editor |
| audio | `DeckContentService` returns the spoken text of each side for lessons |
| ai-agents | agents edit cards only through the deck document |
