# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | browser, breadcrumbs, dialogs, deck page tabs, settings, AI lock switch | enforce folder rules on its own (it only mirrors them) |
| gateway | routes `/api/decks*`, `/api/folders*` to cards behind the session | — |
| cards `decks` | decks, folders, placement rules, AI lock, delete hooks | know about cards or reviews directly |
| cards `cards`, `review` | delete a deck's cards and progress through hooks | — |
| cards group (agent deck port) | refuses agent writes when `ai_locked` | let agents change `ai_locked` |
