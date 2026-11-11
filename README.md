## mneme-contracts

Contracts between mneme services: gRPC APIs in `proto/`, generated Go code in
`gen/go` (committed, so services only need `go get`). Event schemas for NATS
will live here too once services start publishing events.

| package | owner | callers |
| --- | --- | --- |
| `mneme.users.v1.UserService` | users | services that show user profiles |
| `mneme.cards.v1.UserDataService` | cards | users, when an account is deleted |

```
task lint
task generate
task breaking   # against main
```

Rules: packages are versioned (`v1`), fields are never renumbered or reused,
breaking changes go to a new version.
