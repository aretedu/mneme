# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | edits blocks, renders plugins, lazy-loads KaTeX and highlight.js | trust its own validation; the server is the source of truth |
| cards `cards` | documents, projections, photos, bulk create and deck-wide apply | render anything |
| cards `plugins` | manifests, parameter validation, install state, plain text hooks | store documents |
| drive | photo bytes and quota | resize or inspect images |
