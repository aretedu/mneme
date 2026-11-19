# Business context

- People learning poems by heart: pupils, actors, people who want a repertoire
  of their own poems. They learn a stanza at a time, out loud, over days.
- Authorship is a field the user fills in: `own` or `other` plus an author
  name. It is on the user's conscience; checking it would need human
  moderators and matters only once poems can be published.
- There is no public catalog. The owner decided on 2026-11-19 that it would
  turn into a place to publish pirated poems; poems are private.
- Stress marks are essential for Ukrainian poetry (rhythm, heteronyms like
  за́мок/замо́к) and for the speech engine, which reads `+` before a vowel.
  They are placed automatically only when the dictionary is unambiguous; the
  user decides the rest.
- Learning trusts the user: there is no microphone check. Server-side speech
  recognition is too heavy for the current hardware, paid speech-to-text too
  expensive, so it was postponed.
- Associations are per line, not per word: people remember a line as a whole
  ("nobody learns a word inside a sentence"). In the `images` stage the other
  lines stay visible and the associated ones are replaced by the drawing.
- Intonation sheets (how the user wants a line to sound) were postponed: the
  current Piper voices cannot change pitch per word. When added they must be
  engine-agnostic markup that each engine applies as far as it can.
- Limits: 2000 poems per user, 20 000 characters, 1000 lines and 300
  stanzas per poem, 300 characters per line, 300 drawings and 50 recordings
  per poem, 10 MiB per recording.
