## cards group

Flashcards with spaced repetition for the mneme platform: decks, cards with photos,
spaced repetition review, a deck registry and import/export. A group of the mneme
monolith (`internal/cards`) with six modules; the app is built and run from the repo
root ([README](../../README.md)), shared Go code is in [kit](../../kit), the UI in [web](../../web).

## layout

- `cards.go` — group config, `New` (modules on one pool, schema `cards`), `Handler`, `Workers`,
  `DeleteUserData`, `ReleaseFiles` and the getters `internal/mneme` uses
- `<module>/module.go` — module constructor, routes and the API other modules may use
- modules: `plugins` (card extensions), `decks` (with visibility), `cards` (every card belongs to one deck, at most one photo),
  `review` (FSRS, SM-2 or Leitner scheduling per deck), `registry` (public and shared decks, copies),
  `transfer` (import/export; parsers in `transfer/format`); pure package `content` (document model)
- modules never import each other; the group package wires them through consumer-side ports
  (`bridge.go` adapts cards for review, `registry_bridge.go`, `transfer_bridge.go`) and delete hooks:
  deleting a deck deletes its cards, deleting a card deletes its review state, deleting a deck drops its review settings
- infrastructure code (http, middleware, auth header, logging, postgres, telemetry) comes from `kit`

## auth

Sign-in lives in the users group. The app trusts the user id from the `MNEME_AUTH_USER_ID_HEADER` header
(`X-User-ID` by default). It must only be reachable through the gateway in
`infra`, which is the only place that sets this header. Every deck, card and review
state belongs to a user; other users' data behaves as not found.

## config

Shared settings (`MNEME_DATABASE_URL`, HTTP, log, telemetry, auth headers,
audit) are in the root [README](../../README.md). The group reads:

| env | default |
| --- | --- |
| `MNEME_DECKS_MAX_BODY_BYTES` | `65536` |
| `MNEME_CARDS_MAX_BODY_BYTES` | `65536` |
| `MNEME_CARDS_MAX_IMAGE_BYTES` | `10485760` |
| `MNEME_REVIEW_MAX_BODY_BYTES` | `65536` |
| `MNEME_REVIEW_NEW_CARDS_PER_DAY` | `20` |
| `MNEME_REVIEW_ALGORITHM` | `fsrs` (`sm2`, `leitner`), used by decks set to `auto` |
| `MNEME_REVIEW_RETIRE_AFTER` | `0` (never), default for decks without settings |
| `MNEME_REVIEW_RETENTION` | `0.9`, default FSRS target |
| `MNEME_REVIEW_RECALLS_PER_DAY` | `5`, retired cards the due queue brings back per day |
| `MNEME_REVIEW_RECALL_AFTER_DAYS` | `30`, how long a retired card stays unseen before it can come back |

Each module owns its tables in schema `cards` and its migrations table
(`<module>_schema_migrations`).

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
| `GET` | `/api/review/queue?deckId=&limit=` | due cards (oldest first), long-unseen retired cards, then new ones; `limit` 1..100, default 20 |
| `GET` | `/api/review/session?deckId=` | the deck's saved review pass: resumes an open one, otherwise starts one from the due queue; `{kind,due,new,repeats,reviewed,waiting,canUndo,cards}` with up to 3 next cards |
| `POST` | `/api/review/session/answer?deckId=` | `{"cardId","grade"}` grades the current card of the pass; another card → 409 |
| `POST` | `/api/review/session/round?deckId=` | a new pass over every card of the deck («перевірити ще») |
| `POST` | `/api/review/session/undo?deckId=` | takes back the last answer of the pass and shows that card again |
| `POST` | `/api/review/session/restart?deckId=` | takes back every answer of the pass and starts it again |
| `POST` | `/api/review/session/shuffle?deckId=` | shuffles the cards left in the pass |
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
| `POST` | `/api/decks/{id}/split` | `{"size"}` splits the deck into parts of `size` cards in card order: the deck keeps the first part, the others become new decks in the same folder with the same description, review settings and AI lock; names get ` (i/N)`; 2..50 parts, otherwise 422 |
| `GET` | `/api/decks/{id}/document` | the deck as an editable JSON document, `ETag` = its version |
| `POST` | `/api/decks/{id}/document/plan` | `If-Match` + edited document → what would change |
| `PUT` | `/api/decks/{id}/document` | `If-Match` + edited document → applies it, returns the plan and the new document |

In process, `cards.Group` gives `DeleteUserData` (account deletion), `ReleaseFiles`
(drive asks to drop references to photos a user deletes in the library) and the
modules behind the assistant's deck port (`internal/mneme/agent.go`): list decks
with card counts and folder paths, read a deck as the JSON document, import a
document as a new deck or into a deck, plan or apply an edited document, split a
deck, delete a deck. Every change to an existing deck is refused while the deck has `ai-lock` on;
a stale document version and format problems (with the per-card list) are refusals too.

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
produced. The bytes live in [drive](../drive) and count against the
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
- links go through `kit/fetch`: https on port 443 only, no credentials,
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
leaves the regular schedule but stays in the deck; once it has gone unseen for
`MNEME_REVIEW_RECALL_AFTER_DAYS`, the due queue brings it back, oldest first, at most
`MNEME_REVIEW_RECALLS_PER_DAY` per day (a good answer keeps it retired); `again` resets the streak and brings a
retired card back, `POST /api/review/cards/{id}/restore` does the same by hand. Every
state keeps `reviews` (answers in total), `streak` and `reviewedAt`.

A review pass is saved per user and deck (`review_sessions`): the cards left in order,
the repeats, how many were answered and a version for concurrent tabs. A due pass is
built from the due queue; a round («перевірити ще») holds every card of the deck, seen
ones oldest review first, then new ones in deck order. «не знаю» (again, and hard from
API clients) puts the card three places later. Every answer adds a step (`review_session_steps`) with the
card's state before it and the log entry, so undo restores the state and deletes the
entry; restart does this for every step. A step is skipped when the card was answered
again elsewhere since (its `reviewedAt` moved on). A finished pass stays on the done
screen, with undo, for the rest of the user's day while nothing new is due; once cards
are due again, opening the deck starts a new due pass.

Every answer is also appended to `review_log` (grade, previous and new interval, ease,
algorithm, stability, difficulty) in the same transaction as the state update, so FSRS
weights can later be fitted per user; deleting a card deletes its history.

"Today" is the day in the `X-Timezone` request header (IANA name, the frontend sends
the browser's zone; UTC when absent, 400 when unknown). The queue shows at most
`MNEME_REVIEW_NEW_CARDS_PER_DAY` new cards per day, counted over the cards it is built
from, and reports the rest as `newTotal`.

## in-process API

`DeleteUserData` deletes all decks of a user through the usual cascade (cards,
review states, review log) and the group's audit events; the users deletion hook
calls it through `internal/mneme`.

For the admin console (`internal/mneme/admincards.go`): library summary (counts,
reviews per day for 30 days, installed plugins), folders, decks with card counts and
algorithm, deck cards with documents and review state, review log, unpublish (back to
private), remove a deck.

Audit: user actions are recorded in `cards.audit_events` (shared migrations from
`kit/audit`, applied by `infra/postgres/migrate.sh`) and erased with the account.

## observability

Traces, metrics and logs are pushed over OTLP/HTTP when the
`MNEME_TELEMETRY_*_ENDPOINT` variables are set (the infra stack sets them):

- traces: a span per request named after the route, a span per SQL query
  (named after the sqlc query), spans around queue, answer, stats and the deck
  deletion cascade; every log line carries `trace_id` and `span_id`
- metrics: `http.server.*` by route and status, `db.client.operation.duration`
  by `mneme_module` and query, pgx pool stats, Go runtime, and domain counters
  `mneme.review.answers{mneme.grade,mneme.new,mneme.algorithm,mneme.retired}`, `mneme.{decks,cards}.{created,deleted}`,
  `mneme.cards.images_stored`, `mneme.decks.{copied,visibility_changes}`,
  `mneme.transfer.imports{mneme.outcome}`, `mneme.transfer.exports`

## development

Run, test, lint and generate from the repo root (see the root [README](../../README.md)).
A new migration: `task migrate:create DIR=internal/cards/cards -- name`.
