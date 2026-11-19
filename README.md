## mneme-contracts

Contracts between mneme services: gRPC APIs in `proto/`, generated Go code in
`gen/go` (committed, so services only need `go get`). Event schemas for NATS
will live here too once services start publishing events.

| package | owner | callers |
| --- | --- | --- |
| `mneme.users.v1.UserService` | users | services that show user profiles |
| `mneme.cards.v1.UserDataService` | cards | users, when an account is deleted |
| `mneme.cards.v1.DeckContentService` | cards | audio, to read the spoken text of a deck |
| `mneme.cards.v1.AgentService` | cards | assistant, for the MCP tools of AI agents; refuses changes to decks locked against AI |
| `mneme.audio.v1.UserDataService` | audio | users, when an account is deleted |
| `mneme.poetry.v1.UserDataService` | poetry | users, when an account is deleted |
| `mneme.drive.v1.FileService` | drive | services that store files (cards, audio, poetry) |
| `mneme.drive.v1.FileOwnerService` | every service storing files in drive | drive, before a user deletes a file |
| `mneme.drive.v1.UserDataService` | drive | users, when an account is deleted |

```
task lint
task generate
task breaking   # against main
```

Rules: packages are versioned (`v1`), fields are never renumbered or reused,
breaking changes go to a new version.
