# Backend structure

`assistant/internal/concierge`:

- `domain`: routes (`small_talk` is decided in code, the rest by Jev),
  tones, social kinds, intents, confirm answers, scores, conversations,
  messages, reports, pending actions; `policy.go` with `Thresholds`,
  `Decide` (social, atomic signals, injection flag) and `ConfirmAnswer`.
- `help`: `uk.json` help articles (id, title, what, examples, answer) whose
  answers name the exact UI labels; Jev picks one for «how do I» messages.
- `replies`: `uk.json` templates, `chips.<kind>` suggestion lists,
  `Pick(key, seed, vars, avoid)` that skips texts already said and `Fresh`;
  tests guard against robotic phrases, more than one exclamation mark,
  unknown slots, long variants and repeated openings.
- `usecase.Service`: `Status`, `Chat`, `Confirm`, `History`, `Reports`,
  `SetReportStatus`, `DeleteUserData`, `Cleanup`; `jev.go` holds the
  shortcuts (help, intent, deck list) and duplicate detection. Ports:
  `Repository`, `Classifier` (`Classify`, `Intent`, `Help`, `Duplicate`,
  `Gate`, `Call`), `CallGate` (the Jev check before writes), `voice.go` picks the key (heated, `.again`, time of day) and
  avoids repeats, `gate.go` checks Claude's text (`vet`),
  `Decks`, `Actor` (`Act`, `Execute`, `Describe`), `Notifier`. Metrics
  `mneme.concierge.decisions`, `.reports`, `.outcomes`, `.shortcuts`
  (answered without a generative model), `.guarded` (injection gate),
  `.gate` (Claude replies by outcome), `.calls` (writes by outcome).
- `adapter/out/classifier`: the Jev questions in Ukrainian, `State` (the JSON
  the model sees), `FromVerdict` (averages the two route orders);
  `resolve.go` asks intent, deck, help article and duplicate report, each
  choice in both orders with a companion yes/no.
- `adapter/out/agent`: the Claude system prompt with SKILL.md, nine tools
  (`list_decks`, `get_deck`, `create_deck`, `add_cards`, `update_cards`,
  `delete_cards`, `delete_deck`, `ask_user`, `escalate`), `ToolsFor` keeps
  only the tools of a confident Jev intent plus the read and ask tools,
  outcome priority refused > locked > confirm > escalate > failed > question
  > done.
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
| `POST /api/assistant/chat` | 200, 422 invalid, 429 AI budget used, 503 off or busy |
| `POST /api/assistant/chat/actions/{id}` | 200, 404 unknown or not yours |
| `GET /api/assistant/reports` | 200, 404 for non-developers |
| `PATCH /api/assistant/reports/{id}` | 204, 404, 422 |
| gRPC `UserDataService/DeleteUserData` | OK, InvalidArgument |

`mneme-ai` (repo `ai`): `Classifier`, `Agent`, `Generator` interfaces;
`jev`, `claude`, `gemini` clients; `aitest` fakes. Errors `ErrBusy`,
`ErrRefused`, `ErrUnusable`, `ErrRequest`.
