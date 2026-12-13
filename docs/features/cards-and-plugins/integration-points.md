# Integration points

| with | how |
| --- | --- |
| library (drive) | `internal/drive/client` upload, open, copy, delete; drive asks cards to release files through `internal/mneme/bridges.go::fileOwners` |
| review | review reads cards through the app bridge; card deletion forgets review state |
| registry | `CopyDeck` copies cards and photo files to the new owner |
| deck-document | `CreateMany` and `ApplyDeck` are the write paths for import and the JSON editor |
| ai-agents | agents edit cards only through the deck document |
