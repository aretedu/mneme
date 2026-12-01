# Backend structure

Two modules in `audio/internal`: `speech` and `lessons`; the app runs the
lessons workers next to HTTP and gRPC (`service.App.Workers`).

| endpoint | what |
| --- | --- |
| `GET /api/audio/voices` | installed voices, default per language |
| `GET/POST /api/audio/characters`, `PUT/DELETE /api/audio/characters/{id}` | characters |
| `PUT /api/audio/characters/{id}/public` | publish |
| `GET /api/audio/registry/characters`, `POST .../{id}/copy` | registry |
| `POST /api/audio/preview` | `audio/ogg`, not stored, ≤ 300 characters |
| `POST /api/audio/lessons` | lesson job |
| `POST /api/audio/lessons/{id}/rebuild` | new lesson without the excluded cards (409 for a lesson without a card list) |
| `GET /api/audio/jobs`, `GET/DELETE /api/audio/jobs/{id}` | jobs |

A full library is 507, a busy synthesizer 429 (queue wait 10 s). gRPC:
`mneme.audio.v1.UserDataService`, `mneme.drive.v1.FileOwnerService`.
Binaries: sherpa-onnx shared libraries, `espeak-ng` and `ffmpeg` processes.
