# Known gotchas

- Jev leans to the first option in a choice; the route is asked twice in
  opposite orders. Do not drop `route_reversed` to save tokens.
- The confirm choice lists «approve» last on purpose (first-option bias must
  never approve a deletion); keep it last.
- The injection gate is one layer: Jev does not treat input as hostile, so
  tool limits, confirmations and the AI lock stay in place. Inside a run the
  layers are: deck data between per-run markers, links only from the user's
  own messages, a Jev check before each write, six reads and three writes.
- Image links in cards are downloaded by mneme when saved, so a link in a
  write is an exfiltration channel; only links the user typed pass
  (`agent/links.go`, `domain.Links`). A user who wants a picture must paste
  its link in the chat.
- A 30-card deck in one tool call ran out of output tokens (4096 then);
  Claude now writes parts of 15 and `create_deck` intent also allows
  `add_cards`. The call gate questions say that a part of a big deck and
  cards Claude invents on the user's topic follow from the request; without
  that Jev blocked them (seen live 2026-12-06).
- The chat request may run for minutes: the handler moves its write
  deadline to six minutes; the gateway must not buffer
  `text/event-stream`.
- Deck links are only in the live reply; the history endpoint does not
  return them.
- The call gate fails closed: a Jev outage stops all chat writes, reads and
  replies still work.
- Every reply Claude writes goes through the Jev gate (`classifier/gate.go`);
  Jev only sees `facts` and `evidence`, so a tool whose output the reply may
  quote must call `note()`, or good replies about it fall back to templates.
- Haiku likes to comment on its earlier replies and to add totals; the gate
  rejects both (seen live on 2026-12-06), and the system prompt forbids them.
  A spike in `mneme.concierge.gate{mneme.gate="unsupported"}` after a prompt
  or model change means Claude drifted, not that Jev broke.
- A Jev error or timeout on the gate shows the template, never the
  unchecked text.
- Help answers quote UI labels; a renamed button in web must be renamed in
  `help/uk.json` too.
- Thresholds are tuned on paper only; run `task eval` with a real key before
  trusting them and after any change to instructions, options or the model.
- The daily AI budget counts model cost, not messages: a busy Jev reports no
  tokens and costs nothing, a Sonnet retry costs about twenty times Haiku.
- Only one clarifying question per message chain; the second answer is routed
  as uncertain.
- The AI lock is recognised by the cards status `FailedPrecondition`; if cards
  starts using that code for anything else, the chat will call it a lock.
- Pending deletions are checked against the deck when prepared, not when
  confirmed; cards the user removed in between are skipped by cards.
- Reports are for admins: the `admin` role from users (`X-User-Role`), granted only by
  `task admin:grant` in infra.
- Account deletion now waits for the assistant; if it is down, the deletion
  fails and the user can retry.
- The concierge API is camelCase like the rest of mneme; older notes in the
  design used snake_case.
