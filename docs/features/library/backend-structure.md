# Backend structure

Module `internal/drive/files`.

| endpoint | what |
| --- | --- |
| `GET /api/drive/usage` | `{usedBytes, quotaBytes, files}` |
| `GET /api/drive/files?sort=recent\|size&limit=&offset=` | own files |
| `GET /api/drive/files/{id}/content` | file bytes, `nosniff`, `CSP: sandbox` |
| `DELETE /api/drive/files/{id}` | release, delete, freed bytes |

In-process file API `internal/drive/client.Client` (from `drive.Group.Client(<group>)`):
`Store`, `Open`, `Copy`, `Delete`. Before a library delete drive calls its `Owners`
port, which `internal/mneme/bridges.go::fileOwners` routes to the owning group's
`ReleaseFiles`. A full library is `client.ErrQuota`, which owners turn into HTTP 507.
`drive.Group.DeleteUserData` removes files, objects and audit events.

Config: `MNEME_FILES_*` (default quota, max file 25 MiB, page size),
`MNEME_STORAGE_*` (endpoint `host:port`, keys,
bucket, region, TLS). The bucket is created on start if missing.
