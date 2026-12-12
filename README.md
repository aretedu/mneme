## mneme-cards

Flashcards with spaced repetition for the mneme platform: decks, cards with photos,
spaced repetition review, a deck registry and import/export. One service, five modules. Shared Go code lives in
[mneme-kit](../kit), the local stack (postgres, gateway, observability) in [mneme-infra](../infra),
the UI in [mneme-web](../web).

## layout

- `cmd/cards/main.go` — entrypoint, calls `app.Run`
- `internal/app` — config loading (`config.go`), dependency wiring, middleware chain, run, graceful shutdown (`app.go`)
- `internal/<module>/module.go` — module constructor, routes and the API other modules may use
- modules: `plugins` (card extensions), `decks` (with visibility), `cards` (every card belongs to one deck, at most one photo),
  `review` (FSRS, SM-2 or Leitner scheduling per deck), `registry` (public and shared decks, copies),
  `transfer` (import/export; parsers in `internal/transfer/format`)
- modules never import each other; `internal/app` wires them through consumer-side ports
  (`bridge.go` adapts cards for review) and delete hooks:
  deleting a deck deletes its cards, deleting a card deletes its review state, deleting a deck drops its review settings
- infrastructure code (http server, middleware, auth header, logging, postgres, telemetry) comes from `mneme-kit`
- `.sqlc.yaml`, `.mockery.yaml` — codegen configs in the project root

## auth

Sign-in lives in mneme-users. The service trusts the user id from the `MNEME_AUTH_USER_ID_HEADER` header
(`X-User-ID` by default). It must only be reachable through the gateway in
`mneme-infra`, which is the only place that sets this header. Every deck, card and review
state belongs to a user; other users' data behaves as not found.

## config

| env | default |
| --- | --- |
| `MNEME_LOG_LEVEL` | `INFO` |
| `MNEME_LOG_ADD_SOURCE` | `false` |
| `MNEME_HTTP_ADDR` | `:8080` |
| `MNEME_HTTP_READ_HEADER_TIMEOUT` | `5s` |
| `MNEME_HTTP_READ_TIMEOUT` | `10s` |
| `MNEME_HTTP_WRITE_TIMEOUT` | `10s` |
| `MNEME_HTTP_IDLE_TIMEOUT` | `60s` |
| `MNEME_HTTP_SHUTDOWN_TIMEOUT` | `10s` |
| `MNEME_HTTP_MAX_HEADER_BYTES` | `16384` |
| `MNEME_GRPC_ADDR` | `:9090` |
| `MNEME_GRPC_SHUTDOWN_TIMEOUT` | `10s` |
| `MNEME_AUTH_USER_ID_HEADER` | `X-User-ID` |
| `MNEME_AUDIT_DATABASE_URL` | required; this service's own database |
| `MNEME_AUDIT_RETENTION` / `_PURGE_EVERY` | `8760h` / `24h` |
| `MNEME_DECKS_DATABASE_URL` | required |
| `MNEME_DECKS_MAX_BODY_BYTES` | `65536` |
| `MNEME_CARDS_DATABASE_URL` | required |
| `MNEME_CARDS_MAX_BODY_BYTES` | `65536` |
| `MNEME_REVIEW_DATABASE_URL` | required |
| `MNEME_REVIEW_MAX_BODY_BYTES` | `65536` |
| `MNEME_REVIEW_NEW_CARDS_PER_DAY` | `20` |
| `MNEME_REVIEW_ALGORITHM` | `fsrs` (`sm2`, `leitner`), used by decks set to `auto` |
| `MNEME_REVIEW_RETIRE_AFTER` | `0` (never), default for decks without settings |
| `MNEME_REVIEW_RETENTION` | `0.9`, default FSRS target |
| `MNEME_CARDS_MAX_IMAGE_BYTES` | `10485760` |
| `MNEME_DRIVE_GRPC_TARGET` | required, mneme-drive gRPC (photo files) |
| `MNEME_DRIVE_TIMEOUT` | `30s` |
| `MNEME_USERS_GRPC_TARGET` | required, mneme-users gRPC (author names in the registry) |
| `MNEME_USERS_TIMEOUT` | `2s` |
| `MNEME_TELEMETRY_SERVICE_NAME` | `mneme-cards` |
| `MNEME_TELEMETRY_ENVIRONMENT` | `local` |
| `MNEME_TELEMETRY_TRACES_ENDPOINT` | empty (traces off) |
| `MNEME_TELEMETRY_METRICS_ENDPOINT` | empty (metrics off) |
| `MNEME_TELEMETRY_LOGS_ENDPOINT` | empty (logs stay on stdout only) |
| `MNEME_TELEMETRY_TRACE_SAMPLE_RATIO` | `1` |
| `MNEME_TELEMETRY_METRICS_INTERVAL` | `15s` |

Each module owns its tables and its migrations table (`<module>_schema_migrations`),
so the URLs may point to one database or to separate ones.

## api

| method | path | notes |
| --- | --- | --- |
| `GET` `POST` | `/api/decks` | `{"name","description"}` |
| `GET` `PUT` `DELETE` | `/api/decks/{id}` | delete removes the deck's cards and their review states |
| `GET` | `/api/plugins?q=` | plugin manifests with parameter schemas and `installed` for the caller |
| `PUT` | `/api/plugins/{id}/installed` | `{"installed":bool}`; built-ins are installed until removed |
| `GET` `POST` | `/api/folders` | deck folders, `{"name","parentId"}`, nested up to 6 levels |
| `PUT` `DELETE` | `/api/folders/{id}` | rename or move (no cycles); only an empty folder can be deleted (409) |
| `PUT` | `/api/decks/{id}/folder` | `{"folderId"}` or `null` for the root |
| `GET` | `/api/cards?deckId=` | `deckId` is optional |
| `POST` | `/api/cards` | `{"deckId","title","content"}` or `{"deckId","front","back"}` documents, unknown deck → 422 |
| `GET` `PUT` `DELETE` | `/api/cards/{id}` | `PUT` may move the card to another deck |
| `GET` | `/api/review/queue?deckId=&limit=&mode=` | `due` (default): due cards (oldest first), then new ones, retired skipped; `stale`: reviewed cards, least recently reviewed first; `limit` 1..100, default 20 |
| `GET` | `/api/review/states?deckId=` | review states of the deck's cards (reviews, streak, retired, last review) |
| `POST` | `/api/review/cards/{id}/restore` | bring a retired card back into review |
| `GET` `PUT` | `/api/review/settings?deckId=` | `{"algorithm":"auto"\|"fsrs"\|"sm2"\|"leitner","retireAfter":0..20,"retention":0.7..0.97}`; GET also returns `effective`, `custom` and `algorithms` |
| `GET` | `/api/review/stats?deckId=&days=` | per-day reviews, again and new cards, today, retention; `days` 1..365, default 30 |
| `POST` | `/api/review/cards/{id}` | `{"grade":"again"\|"hard"\|"good"\|"easy"}` → new state |
| `PUT` `GET` `DELETE` | `/api/cards/{id}/image` | `PUT` takes the raw image (`Content-Type` jpeg, png or webp) |
| `PUT` | `/api/decks/{id}/visibility` | `{"visibility":"private"\|"shared"\|"public"}` |
| `PUT` | `/api/decks/{id}/ai-lock` | `{"locked":true}` keeps AI agents from changing or deleting the deck and its cards; only people change it |
| `POST` | `/api/decks/{id}/share-link` | new link token, the old link stops working |
| `GET` | `/api/registry/decks?q=&limit=&offset=` | public decks; `limit` ≤ 50, `offset` ≤ 10000 |
| `GET` | `/api/registry/decks/{id}` | public deck with up to 500 cards |
| `POST` | `/api/registry/decks/{id}/copy` | copies the deck, its cards and photos to the caller |
| `GET` | `/api/registry/shared/{token}` (+ `/copy`) | the same for a deck shared by link |
| `GET` | `/api/registry/{decks/{id},shared/{token}}/cards/{card}/image` | photos of registry decks |
| `GET` | `/api/registry/authors?id=` | display names of up to 50 users |
| `POST` | `/api/decks/import?deckId=&folderId=&name=` | `application/json` deck document; `deckId` adds to an existing deck, otherwise a new one (in `folderId` when given) |
| `GET` | `/api/decks/{id}/export` | the deck as a JSON document, photos as library file ids |
| `GET` | `/api/decks/{id}/document` | the deck as an editable JSON document, `ETag` = its version |
| `POST` | `/api/decks/{id}/document/plan` | `If-Match` + edited document → what would change |
| `PUT` | `/api/decks/{id}/document` | `If-Match` + edited document → applies it, returns the plan and the new document |

gRPC on `MNEME_GRPC_ADDR`: `mneme.cards.v1.UserDataService` (account deletion),
`mneme.drive.v1.FileOwnerService` (drive asks to drop references to photos a user
deletes in the library) and `mneme.cards.v1.AgentService` for the MCP server of
mneme-assistant: list decks with card counts and folder paths, read a deck as
the JSON document, import a document as a new deck or into a deck, plan or apply
an edited document, delete a deck. Every change to an existing deck is refused
with `FAILED_PRECONDITION` while the deck has `ai-lock` on; a stale document
version is `ABORTED`, format problems `INVALID_ARGUMENT` with the per-card list.

## card content and plugins

Each side of a card is a document: `{"blocks":[...]}` with `paragraph`
blocks (a list of `text` and inline `plugin` nodes) and block-level `plugin`
nodes. A plugin node is `{"type":"plugin","plugin":"math","version":1,"params":{...}}`.
`internal/content` holds the document model and its validation (limits on
blocks, nodes, text and size; unknown fields are rejected); `title` and
`content` stay as plain-text projections for CSV, the registry list and
search. Cards created with `title`/`content` only get one paragraph per line.

A plugin is a manifest in `internal/plugins`: id, version, name, description,
author, where it may be placed (inline, block) and a parameter schema
(`string`, `text`, `integer`, `number`, `boolean`, `enum`, with required,
default, length, range, enum values and pattern). The server validates every
node against its schema and rejects unknown parameters, so clients build
their editors from `GET /api/plugins`. Built-in plugins add a server hook for
plain text; rendering happens on the client as a pure
function of the parameters, which is the contract a future user-written
plugin language will target. Built-ins:

| plugin | placement | params |
| --- | --- | --- |
| `math` | inline, block | `latex` (no `\href`, `\url`, macros, includes), `speak` |
| `code` | block | `language` (enum), `code` |
| `cloze` | inline | `answer`, `hint`: hidden on the front during review |

`GET /api/registry/plugins?q=` lists published plugins with the caller's
install state; installs live in the plugins module (`user_plugins`). The editor
offers installed plugins only, while documents are validated against every
available plugin, so copied decks keep working. The math `speak` parameter
is kept so existing decks stay valid; nothing reads it while audio is shelved.
The former `voice` plugin is gone: migrations drop its blocks from cards and
its install rows.

## photos

One photo per card. Uploads are decoded (JPEG, PNG, WebP; up to 10 MB and 40
megapixels), rotated by EXIF orientation, scaled to at most 1600 px and
re-encoded as JPEG (PNG when transparent), so metadata such as GPS never
leaves the service and the stored bytes are always an image the service
produced. The bytes live in [mneme-drive](../drive) and count against the
user's library quota (a full library is `507`); Postgres keeps the drive file
id, size and dimensions. A copied deck copies the files into the new owner's
library. Photos are served with `Content-Security-Policy: default-src 'none'; sandbox`
and `nosniff`.

## registry

A deck is `private` (default), `shared` (anyone signed in with the link; the
token is random and can be rotated) or `public` (listed and searchable).
Copying creates an independent private deck for the caller; the copy keeps
`origin` (source deck and the original author, carried through copies of
copies) and the source counts its copies. Other decks behave as not found.

## deck document

The editor shows a deck as the JSON export format with card ids:
`{"format":"mneme-deck","version":1,"deck":{"name","description"},"cards":[{"id","question","answer","image"}]}`.
The document is the whole deck: a card without `id` is created, a card with an
`id` is updated when its text changed, a card missing from the document is
deleted together with its review progress, and a removed `image` drops the
photo. `image` may be set to another library file id or a public https link
to add or replace a photo; links are downloaded only on `PUT`. `plan` shows the
changes before `PUT` applies them; both need the `ETag` from `GET` in
`If-Match`, so edits made elsewhere meanwhile are never overwritten (`412`).
Card changes are applied in one transaction. The same input limits as JSON
import apply.

## import and export

The only format is the JSON deck document:
`{"format":"mneme-deck","version":1,"deck":{"name","description"},"cards":[{"question","answer","front","back","image"}]}`.
`image` is either the id of a file in the caller's library or a public `https`
link; export writes library file ids, so an export imports back into the same
account with its photos.

Input is treated as hostile:

- size limits before parsing: 2 MiB, 5000 cards, 5000 characters per field,
  valid UTF-8 without NUL, at most 100 different image links per document
- JSON rejects unknown fields and trailing data
- links go through `mneme-kit/fetch`: https on port 443 only, no credentials,
  names like `localhost` or `*.internal` are refused, every resolved address
  is checked at dial time (no loopback, private, link-local, CGNAT, multicast
  or reserved ranges), redirects are re-checked, at most 3 of them, 15 s, the
  image size limit and an `image/*` content type
- library ids only open files the caller owns; each photo is copied as a new
  file, so cards never share one
- images go through the same decode and re-encode as uploads, each distinct
  image once per import
- problems are reported per card in one `422`; a new deck is removed when its
  cards cannot be created; at most 2 imports run at once, others wait 5 s and get 429
- export filenames are derived from the deck name with letters and digits only

Scheduling is pluggable per deck (`review_settings`, one row per user and deck; no row
means the defaults). Every algorithm brings an `again` card back in 10 minutes and counts
a lapse when it had been learned:

| id | algorithm | how |
| --- | --- | --- |
| `fsrs` | FSRS-5 (Ye et al., 2022–2024; the scheduler of Anki ≥ 23.10) | stability and difficulty per card, default weights, interval = time until recall probability falls to the deck's `retention` (0.70–0.97, default 0.90); same-day answers use the short-term formula; SM-2 states are taken over by mapping interval → stability and ease → difficulty |
| `sm2` | SuperMemo-2 (Woźniak, 1990) | ease starts at 2.5 (min 1.3), good gives 1 → 6 → interval × ease days, hard −0.15 ease and ×1.2, easy +0.15 ease and ×1.3, again −0.2 ease |
| `leitner` | Leitner boxes (1972) | boxes of 1, 3, 7, 14, 30, 60, 120, 240 days; good moves one box up, easy two, hard stays, again goes back to the start |
| `auto` | | the service default `MNEME_REVIEW_ALGORITHM` (`fsrs`) |

Retiring: after `retireAfter` consecutive good/easy answers (0 = never, up to 20) a card
leaves the due queue but stays in the deck; `again` resets the streak and brings a
retired card back, `POST /api/review/cards/{id}/restore` does the same by hand. Every
state keeps `reviews` (answers in total), `streak` and `reviewedAt`; the `stale` queue
returns every reviewed card, retired ones included, least recently reviewed first.

Every answer is also appended to `review_log` (grade, previous and new interval, ease,
algorithm, stability, difficulty) in the same transaction as the state update, so FSRS
weights can later be fitted per user; deleting a card deletes its history.

"Today" is the day in the `X-Timezone` request header (IANA name, the frontend sends
the browser's zone; UTC when absent, 400 when unknown). The queue shows at most
`MNEME_REVIEW_NEW_CARDS_PER_DAY` new cards per day, counted over the cards it is built
from, and reports the rest as `newTotal`.

## grpc

`mneme.cards.v1.UserDataService/DeleteUserData` (from mneme-contracts) deletes
all decks of a user through the usual cascade (cards, review states, review log);
mneme-users calls it when an account is deleted. Standard gRPC health service included.

`mneme.cards.v1.AdminService` for the admin service: `GetLibrarySummary` (counts, reviews per day
for 30 days, installed plugins), `ListFolders`, `ListUserDecks` (with card counts and algorithm),
`GetDeckCards` (documents and review state), `ListReviewLog`, `UnpublishDeck` (back to private),
`RemoveDeck`.

Audit: user actions are recorded in `audit_events` of this service's database (shared migrations from `mneme-kit/audit`, applied by the infra `<service>-audit-migrate` job), served by `mneme.audit.v1.AuditService/ListEvents` and erased by `DeleteUserData`.

## observability

Traces, metrics and logs are pushed over OTLP/HTTP when the
`MNEME_TELEMETRY_*_ENDPOINT` variables are set (the infra stack sets them):

- traces: a span per request named after the route, a span per SQL query
  (named after the sqlc query), spans around queue, answer, stats and the deck
  deletion cascade; every log line carries `trace_id` and `span_id`
- metrics: `http.server.*` by route and status, `db.client.operation.duration`
  by module and query, pgx pool stats, Go runtime, and domain counters
  `mneme.review.answers{mneme.grade,mneme.new,mneme.algorithm,mneme.retired}`, `mneme.{decks,cards}.{created,deleted}`,
  `mneme.cards.images_stored`, `mneme.decks.{copied,visibility_changes}`,
  `mneme.transfer.imports{mneme.outcome}`, `mneme.transfer.exports`

## development

Requires [Task](https://taskfile.dev) and sibling checkouts of `mneme-kit` and
`mneme-contracts`: until they are published, `../go.work` (outside every repo)
points the modules at them, and the image is built with the parent folder as context.

```
../go.work:
  go 1.27.3
  use (./cards ./contracts ./kit ./users)
  replace github.com/aretedu/mneme-kit v0.0.0 => ./kit
  replace github.com/aretedu/mneme-contracts v0.0.0 => ./contracts
```

```
task test / task test:race / task lint
task generate           # sqlc + mockery
task run                # against the infra postgres, on 127.0.0.1:8081
task test:integration   # against the infra postgres
task docker:build
task migrate:create MODULE=cards -- name
```

The stack itself (database, migrations, gateway, Grafana) is started from `mneme-infra`.
