# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | previews, audio settings of a deck, characters editor, jobs list | synthesize |
| audio `speech` | voices, text normalization, synthesis, characters | store bytes itself (drive does) |
| audio `lessons` | jobs, workers, lesson rendering | edit cards |
| cards | spoken text of each side (`DeckContentService`) | — |
| drive | stores lessons, quota | — |
