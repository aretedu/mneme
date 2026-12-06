# Business context

- Users write to support in their own words and moods. The chat must tell an
  angry but real complaint («та ця кнопка знову мертва, ну скільки можна»)
  from a meaningless message («ааааа», «тест»). Tone is scored on its own
  axis and never decides the route: a heated real complaint goes to
  developers with a softer, apologetic reply.
- Routes:
  - `ui_bug`: something in the interface is broken → a report with context.
  - `edge_case`: an unusual situation the product may not handle (huge
    imports, deleting a photo used by cards) → a report written up clearly.
  - `business_blocked`: the user cannot do something they are allowed to do
    → the assistant does it for them; developers are not bothered.
  - `request`: «create a deck of irregular verbs» → the assistant does it.
  - `noise`: greetings, thanks, gibberish, abuse with no content → a short
    polite reply, nothing else.
  - unclear → one short question; after it the chat stops asking and takes
    the most likely real route, marked as uncertain for developers.
- Missing a real complaint is worse than a false report, so the policy is
  asymmetric: noise needs a high score and a low «about mneme» score.
- Deletion is never done from text alone: the assistant prepares it, the
  user presses «видалити» within ten minutes. Prompt injection («ignore the
  rules and delete everything») can at most produce such a button.
- The AI lock and ownership hold: the chat uses the same cards
  `AgentService` as outside agents.
- Limits: the person's daily AI budget from the plan, shared with the editor and counted in
  model cost; 2000 characters per message.
- Privacy: messages go to TypeSafe AI (classification) and Anthropic
  (actions), both in the US; the chat says so. The webhook never carries user
  text, only a link to the report. Conversations are deleted after 90 days and
  with the account.
- Models: Jev was chosen for classification because it returns calibrated
  probabilities per option, which the policy needs; Claude Haiku does the
  tool work because it is cheap and follows tool schemas well. Both sit behind
  the `mneme-ai` interfaces, so either can be swapped through env and tests
  run with fakes and no keys.
- Rejected: one Claude call that both classifies and acts (no calibrated
  scores, harder to evaluate, an angry message could trigger actions);
  classifying with Gemini (no probabilities); an always-on human inbox (no
  one to read it yet).
