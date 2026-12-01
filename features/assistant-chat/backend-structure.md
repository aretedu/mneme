# Backend structure

`assistant/internal/concierge`:

- `domain`: routes, tones, scores, conversations, messages, reports, pending
  actions; `policy.go` with `Thresholds` and `Decide`.
- `replies`: `uk.json` templates and `Render(key, seed, vars)`; tests guard
  against robotic phrases, exclamation marks, unknown slots, long variants
  and repeated openings.
- `usecase.Service`: `Status`, `Chat`, `Confirm`, `History`, `Reports`,
  `SetReportStatus`, `DeleteUserData`, `Cleanup`. Ports: `Repository`,
  `Classifier`, `Actor` (`Act`, `Execute`, `Describe`), `Notifier`. Metrics
  `mneme.concierge.decisions`, `.reports`, `.outcomes`.
- `adapter/out/classifier`: the Jev questions in Ukrainian, `State` (the JSON
  the model sees), `FromVerdict` (averages the two route orders).
- `adapter/out/agent`: the Claude system prompt with SKILL.md, nine tools
  (`list_decks`, `get_deck`, `create_deck`, `add_cards`, `update_cards`,
  `delete_cards`, `delete_deck`, `ask_user`, `escalate`), outcome priority
  refused > locked > confirm > escalate > failed > question > done.
- `adapter/out/postgres`: sqlc queries, migrations
  (`concierge_schema_migrations`), `Repository`.
- `adapter/out/webhook`: text or Slack payload with the kind and a link.
- `adapter/in/rest`: the HTTP handler.
- `config`: `MNEME_CONCIERGE_*`; `module.go` builds Jev, Claude and the
  webhook only when their keys or URL are set; `Run` is the cleanup worker.
- `eval`: dataset loader, runner and scoring; `TestLiveJev` runs only with a
  key.

| endpoint | codes |
| --- | --- |
| `GET /api/assistant/chat/status` | 200 |
| `GET /api/assistant/chat` | 200 |
| `POST /api/assistant/chat` | 200, 422 invalid, 429 daily limit, 503 off or busy |
| `POST /api/assistant/chat/actions/{id}` | 200, 404 unknown or not yours |
| `GET /api/assistant/reports` | 200, 404 for non-developers |
| `PATCH /api/assistant/reports/{id}` | 204, 404, 422 |
| gRPC `UserDataService/DeleteUserData` | OK, InvalidArgument |

`mneme-ai` (repo `ai`): `Classifier`, `Agent`, `Generator` interfaces;
`jev`, `claude`, `gemini` clients; `aitest` fakes. Errors `ErrBusy`,
`ErrRefused`, `ErrUnusable`, `ErrRequest`.
