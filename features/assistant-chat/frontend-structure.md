# Frontend structure

- Routes `/assistant` (`{page: "assistant"}`) and `/reports?id=`
  (`{page: "reports", id}`) in `lib/route.ts`; the «асистент» tab in the top
  switch.
- `components/ChatPanel.tsx`:
  - `useChatStatus` loads the status and counts down the remaining messages;
  - `ChatPanel` (variants `page` and `popover`) restores history, sends
    messages, shows replies, «передано розробникам» notes, pending
    deletions with a live expiry, suggestion chips under the last reply
    (a click sends the text), «нова розмова», the privacy note and, for
    developers, a link to reports;
  - `ChatDock` is the round button above the font picker; hidden when the
    chat is off and on `/assistant`;
  - `AssistantPage` hosts the full-page chat.
- `components/ReportsPage.tsx`: filter by status, report cards with context
  (page, tone, scores, failed calls, tool errors, the last messages, user
  agent, version), status buttons; a non-developer gets a 404 and sees «лише
  розробникам».
- `lib/api.ts`: `chat.status/history/send/decide/recentFailures`,
  `reports.list/setStatus`; `createApi` keeps the last five failed calls
  (not 401, not the chat itself), with `failurePath` stripping queries and
  replacing uuids with `:id`.
- `lib/chat.ts`: `chatPage(route)`, `pendingQuestion`, `cardsWord`, `expired`.
- Styles: `.chat*`, `.report*` at the end of `styles.css`.
