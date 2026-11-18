# Known gotchas

- The browser keeps all decks and folders in memory; fine for hundreds, not
  designed for tens of thousands.
- Moving a deck into a folder right after creating it is two requests; a
  failure in between leaves the deck in the root (import does the same
  server-side and removes the deck on failure).
- `ai_locked` is checked when an agent call starts; a lock switched on during
  a long agent write does not cancel it.
- The AI lock does not affect the in-editor Gemini assistant: it only proposes
  text, the person applies it.
