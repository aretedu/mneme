# Backend structure

Module `drive/internal/files`.

| endpoint | what |
| --- | --- |
| `GET /api/drive/usage` | `{usedBytes, quotaBytes, files}` |
| `GET /api/drive/files?sort=recent\|size&limit=&offset=` | own files |
| `GET /api/drive/files/{id}/content` | file bytes, `nosniff`, `CSP: sandbox` |
| `DELETE /api/drive/files/{id}` | release, delete, freed bytes |

gRPC `mneme.drive.v1.FileService`: `UploadFile` (client stream), `DownloadFile`
(server stream), `CopyFile`, `DeleteFiles`; `UserDataService`; callbacks to
`FileOwnerService` of every owner. Quota errors are `RESOURCE_EXHAUSTED`, which
services turn into HTTP 507.

Config: `MNEME_FILES_*` (database, default quota, max file 25 MiB, page size),
`MNEME_OWNERS_GRPC_TARGETS`, `MNEME_STORAGE_*` (endpoint `host:port`, keys,
bucket, region, TLS). The bucket is created on start if missing.
