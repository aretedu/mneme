# Integration points

| with | how |
| --- | --- |
| decks-and-folders | `Create`, `Move`, `Update`, `Delete` on rollback |
| cards-and-plugins | `CreateMany`, `ApplyDeck`; side documents validated by `content` and plugins |
| library | photos via the drive client; quota errors become 507 |
| ai-agents | `AgentService` exposes `ImportDeck`, `GetDeckDocument`, `ApplyDeckDocument` |
| editor-assistant | proposes whole documents that go through the same plan and apply |
| SKILL.md | must change whenever the format changes |
