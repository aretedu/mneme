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
4. `classifier.Classify` sends one Jev request with five questions; a busy
   Jev gives a «try again» reply and stores nothing.
5. The user message and the classification (`concierge_classifications`)
   are stored; `domain.Decide` picks the route or a question.
6. Then:
   - question → `awaiting = clarify` on the conversation, a template reply;
   - noise → a template reply;
   - `ui_bug` / `edge_case` → Claude writes a title and summary
     (`Actor.Describe`), the report goes to `concierge_reports`, the webhook
     is called, a template reply says it was passed on;
   - `business_blocked` / `request` → `Actor.Act`: Claude runs with nine tools
     over `deckops.Ops` (cards gRPC `AgentService`). The result is a template
     reply with the facts (deck, number of cards), a question, a locked deck
     notice, a refusal, or a `failed_task` report.
7. The reply is stored and returned with `route`, `clarify`, `pending` and
   `reported`.

## A deletion

1. Claude calls `delete_cards` or `delete_deck`; the tool reads the deck,
   checks the ids and stores a `concierge_pending_actions` row (ten minutes)
   instead of deleting.
2. The reply carries `pending`; the web shows the deck, the count, up to ten
   card questions and «видалити» / «скасувати».
3. `POST /api/assistant/chat/actions/{id}` takes the row (only the owner, only
   once); approve runs the deletion through `deckops`, cancel or expiry gives
   a template reply.

## A report

1. A developer (listed in `MNEME_CONCIERGE_DEVELOPER_IDS`) opens `/reports`
   from the webhook link or the link under the chat.
2. `GET /api/assistant/reports?status=new`; marking it seen, fixed or
   won't-fix is `PATCH /api/assistant/reports/{id}`.

## Account deletion

mneme-users calls `mneme.assistant.v1.UserDataService/DeleteUserData` after
poetry and before drive; it removes reports, classifications, conversations
with their messages and pending actions.
