# Business context

- One format is easier to document, validate and teach to AI than five. JSON
  keeps rich sides (formulas, code, gaps, voice) that CSV could not.
- Users create decks with ChatGPT or Claude and paste the result; import must
  not require creating an empty deck first.
- Photos travel as references: a library file id (round trip within an account)
  or a public https link that mneme downloads into the library. Files are never
  embedded, so documents stay small and readable.
- Input is hostile: size limits, unknown fields rejected, SSRF-safe downloads,
  images re-encoded.
- Editing the whole deck as text can delete cards; the editor always shows a
  plan first and needs the version the user started from, so nobody overwrites
  someone else's changes silently.
