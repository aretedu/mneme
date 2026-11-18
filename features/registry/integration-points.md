# Integration points

| with | how |
| --- | --- |
| users | gRPC `UserService.BatchGetUsers` for author names (2 s timeout; names fall back to "невідомий") |
| cards-and-plugins | `CopyDeck` copies cards and photos; plugin installs |
| library | drive `CopyFile` for photos; quota of the copier |
| audio | character registry is part of audio |
| deck-document | a copied deck behaves like any other deck in import, export and editing |
