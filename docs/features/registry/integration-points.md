# Integration points

| with | how |
| --- | --- |
| users | `Accounts().BatchGet` through `internal/mneme/bridges.go::authors` for author names (names fall back to "невідомий") |
| cards-and-plugins | `CopyDeck` copies cards and photos; plugin installs |
| library | drive `CopyFile` for photos; quota of the copier |
| deck-document | a copied deck behaves like any other deck in import, export and editing |
