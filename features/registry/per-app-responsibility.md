# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | registry sections, search with debounce in the URL, previews, copy buttons, share panel | show private decks of others |
| cards `decks` | visibility, share tokens, origin, copy counters | — |
| cards `registry` | browse, preview, copy decks; plugin listing with install state | write cards directly (goes through `CopyDeck`) |
| cards `cards` | copies cards and asks drive to copy photos | — |
| audio | publishes and copies characters | — |
| users | author display names over gRPC | — |
| drive | copies photo files to the new owner | — |
