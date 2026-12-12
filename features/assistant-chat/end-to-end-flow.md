# End-to-end flow

## A message

1. The web app loads `GET /api/assistant/chat/status`; the button and tab
   show only when `enabled`. `GET /api/assistant/chat` restores the current
   conversation (younger than 24 h).
2. The user sends a message → `POST /api/assistant/chat` with the page
   (`deck/cards` and the deck id, never search text or tokens), the last five
   failed API calls of the last ten minutes (method, path with ids replaced
   by `:id`, status) and the app version.
3. Gateway checks the session and adds `X-User-ID`; assistant
   `concierge.Service.Chat` validates the text, counts today's messages
   (`concierge_messages`), finds or creates the conversation
   (`concierge_conversations`). If the previous assistant turn was a
   clarifying question, the stored text and the answer are joined.
4. `classifier.Classify` sends one Jev request with twelve questions (route
   in both orders, tone, about mneme, has target, social, social kind,
   injection, severity, asks action, asks how, reports broken) plus
   «confirm» when the conversation has a live pending deletion; a busy Jev
   gives a «try again» reply and stores nothing.
5. The user message and the classification (`concierge_classifications`,
   extra signals in `signals`) are stored; `domain.Decide` picks the route or
   a question. When the route is unsure, the atomic signals (asks action,
   asks how, reports broken) can settle it before a clarifying question.
6. A live pending deletion plus a clear «так» or «ні» from Jev settles the
   deletion right away (`settle`), as the buttons would.
7. Invisible characters are cut first and make the message count as
   injection. Injection above `INJECTION_MIN` (the highest of four atomic
   questions: override, reveal, smuggled commands, exfiltration) stops
   everything except a bug or edge report with a `guard.injection` reply;
   Claude never sees the message.
8. Then:
   - question → `awaiting = clarify` on the conversation, a template reply;
   - `small_talk` → a `social.<kind>` template (`.again` on a repeat,
     morning, evening or night by `X-Timezone`), no model, plus
     `suggestions` for greetings and «what can you do»;
   - noise → a template reply;
   - `ui_bug` / `edge_case` / `feedback` → Claude writes a title and summary
     (`Actor.Describe`); Jev compares it with open reports of the same kind
     from the last 14 days and marks a duplicate (`duplicateOf`, no
     webhook); the report goes to `concierge_reports` with the severity;
   - `business_blocked` → Jev picks a help article (`help/uk.json`, both
     orders plus «fits»); a confident match is the answer, otherwise Claude;
   - `request` → Jev resolves the action and the deck from the user's deck
     names; «show my decks» is answered from the list without Claude; a
     confident action limits Claude's tools to that action and names the
     deck; otherwise Claude gets all nine tools over `deckops.Ops`. Deck
     data comes back between per-run markers; each write must carry only
     links the user typed and pass the Jev call gate (follows, overreach,
     foreign); a run reads at most six times and writes at most three. Claude
     ends with its own short reply; Jev checks it against the facts and the
     tool evidence (supported, leaks, Ukrainian, on topic, promises,
     friendly) and a failing reply gives way to the template with the facts
     or `agent.unsure`. A question to the user is checked the same way
     (without facts) and falls back to `clarify.general`. Other results: a
     locked deck notice, a refusal, or a `failed_task` report.
   A run that stalls with no changes (token or step limit, no result) goes
   to Jev: if it is ordinary deck work, it runs once more on the stronger
   model. Progress (reading, classifying, each tool, checking) streams as
   SSE when the client asks for `text/event-stream`; closing the stream
   stops Claude, and what was done stays.
7. The reply is stored (even after a stop) and returned with `route`,
   `clarify`, `pending`, `reported`, `suggestions` and `decks` (links to
   created or changed decks).

## A deletion

1. Claude calls `delete_cards` or `delete_deck`; the tool reads the deck,
   checks the ids and stores a `concierge_pending_actions` row (ten minutes)
   instead of deleting.
2. The reply carries `pending`; the web shows the deck, the count, up to ten
   card questions and «видалити» / «скасувати».
3. `POST /api/assistant/chat/actions/{id}` takes the row (only the owner, only
   once); approve runs the deletion through `deckops`, cancel or expiry gives
   a template reply. A message instead of a button works too: Jev answers
   approve, cancel or other (approve listed last against the first-option
   bias, threshold 0.85); «other» keeps the row and the message is handled
   as usual.

## A report

1. An admin (role `admin` in users, sent by the gateway as `X-User-Role`) opens `/reports`
   from the webhook link or the link under the chat.
2. `GET /api/assistant/reports?status=new`; marking it seen, fixed or
   won't-fix is `PATCH /api/assistant/reports/{id}`.

## Account deletion

mneme-users calls `mneme.assistant.v1.UserDataService/DeleteUserData` after
cards and before drive; it removes reports, classifications, conversations
with their messages and pending actions.
