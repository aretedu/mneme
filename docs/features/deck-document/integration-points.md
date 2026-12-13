# Integration points

| with | how |
| --- | --- |
| decks-and-folders | `Create`, `Move`, `Update`, `Delete` on rollback |
| cards-and-plugins | `CreateMany`, `ApplyDeck`; side documents validated by `content` and plugins |
| library | photos via the drive client; quota errors become 507 |
| ai-agents | the deck port (`internal/mneme/agent.go`) exposes `Import`, `GetDocument`, `Apply` |
| SKILL.md | must change whenever the format changes |
