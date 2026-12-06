# Known gotchas

- The per-minute limit is per instance; several assistant replicas multiply
  it. The daily AI budget is in Postgres and holds across replicas.
- Large decks may hit `MAX_OUTPUT_TOKENS`; the assistant then replies that the
  document is too large and changes nothing.
- The model returns whole documents; in edit mode it must keep card ids, and
  the plan step is the safety net if it drops some.
- The prompt tells the model to treat card text as data and Jev checks the
  user's message, but injection through card text cannot be ruled out; the
  new-link note, the diff (new links are flagged) and the plan make any
  effect visible before it is saved.
- Without `document` in the schema's required list Haiku sometimes left it
  out and described changes it never made; both fields are required.
- A refused or off-task message still spends budget: the Jev call is paid.
