# Backend structure

Repo `poetry`, hexagonal modules like the other services: `domain`,
`usecase` (ports + service), `adapter/in/rest`, `adapter/out/postgres`
(sqlc), `module.go`, wired in `internal/app`.

- `internal/verse`: normalization, stanzas, words, keys, stress helpers
- `poems`: CRUD, folders, `OnChange`/`OnDelete` hooks, optimistic `version`
- `stress`: `Load` worker (hash, batch COPY, replace in one transaction,
  advisory lock), `Lookup`, `Analyze`, `Apply` (the poems `Stresser` port)
- `learning`: `domain.Progress.Answer` (stages + SM-2), `domain.Next`,
  repository `Answer` with poem advisory lock and `FOR UPDATE`
- `associations`: drawing validation, `Reanchor`, `Attached` for learning
- `recordings`: content sniffing, drive storage, `ReleaseFiles`

Status codes: `404` missing poem or item, `409` stale `version`, stale
learning step or non-empty folder, `413` recording too large, `422`
validation, `507` library full.

Workers: `stress.Run` loads the dictionary once at start and then waits.

gRPC server: `mneme.poetry.v1.UserDataService`, `mneme.drive.v1.FileOwnerService`.

Configuration: see `poetry/README.md`.
