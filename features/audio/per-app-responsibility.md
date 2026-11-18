# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | speak buttons, previews, audio settings of a deck, characters editor, jobs list | synthesize |
| audio `speech` | voices, text normalization, synthesis, clips, characters | store bytes itself (drive does) |
| audio `lessons` | jobs, workers, bundle and lesson rendering | edit cards |
| cards | spoken text and voice of each side (`DeckContentService`) | — |
| drive | stores clips and lessons, quota | — |
