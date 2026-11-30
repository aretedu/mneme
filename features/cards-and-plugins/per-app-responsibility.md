# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | edits blocks, renders plugins, lazy-loads KaTeX and highlight.js | trust its own validation; the server is the source of truth |
| cards `cards` | documents, projections, photos, bulk create and deck-wide apply | render anything |
| cards `plugins` | manifests, parameter validation, install state, spoken text hooks | store documents |
| drive | photo bytes and quota | resize or inspect images |
| audio | reads the spoken text of sides through `DeckContentService` for lessons | edit cards, speak single cards |
