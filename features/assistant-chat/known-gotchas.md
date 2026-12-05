# Known gotchas

- Jev leans to the first option in a choice; the route is asked twice in
  opposite orders. Do not drop `route_reversed` to save tokens.
- The confirm choice lists «approve» last on purpose (first-option bias must
  never approve a deletion); keep it last.
- The injection gate is one layer: Jev does not treat input as hostile, so
  tool limits, confirmations and the AI lock stay in place.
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
- The daily limit counts stored user messages; a busy Jev stores nothing and
  costs the user nothing.
- Only one clarifying question per message chain; the second answer is routed
  as uncertain.
- The AI lock is recognised by the cards status `FailedPrecondition`; if cards
  starts using that code for anything else, the chat will call it a lock.
- Pending deletions are checked against the deck when prepared, not when
  confirmed; cards the user removed in between are skipped by cards.
- The developer list is an env allowlist; there is no admin role yet.
- Account deletion now waits for the assistant; if it is down, the deletion
  fails and the user can retry.
- The concierge API is camelCase like the rest of mneme; older notes in the
  design used snake_case.
