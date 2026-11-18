# Known gotchas

- Limits are per instance and reset on restart; several assistant replicas
  would multiply them.
- Large decks may hit `MAX_OUTPUT_TOKENS`; the assistant then replies that the
  document is too large and changes nothing.
- The model returns whole documents; in edit mode it must keep card ids, and
  the plan step is the safety net if it drops some.
- The prompt tells the model to treat card text as data, but prompt injection
  through card text cannot be ruled out; the diff and plan make any effect
  visible before it is saved.
