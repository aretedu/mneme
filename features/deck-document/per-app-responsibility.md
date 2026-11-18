# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | editor, live checks, formatting, plan screen, file picking | apply anything without the plan and version |
| cards `transfer` | parse, validate, resolve images, diff, apply through decks and cards | write tables of other modules directly |
| cards `cards` | `CreateMany`, `ApplyDeck` with photos in one transaction | — |
| drive | stores photo copies | — |
| kit `fetch` | downloads links safely | follow redirects to private networks |
| assistant | builds documents for agents and the editor assistant | apply documents itself (always through cards) |
