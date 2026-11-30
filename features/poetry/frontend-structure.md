# Frontend structure

Routes (`web/src/lib/route.ts`): `/poems`, `/poems/f/<folder>`,
`/poems/new?folder=`, `/poem/<id>` with tabs `learn`, `pictures`, `audio`,
and `/poem/<id>/edit`. The header has a "вірші" section.

- `PoetryArea` (lazy chunk) loads poems, folders and the learning overview and
  renders the page for the route
- `PoemBrowser`: folders and poems with progress bars and due counts; reuses
  `NameDialog`, `MoveDialog`, `ConfirmDialog`, `ItemMenu` from DeckBrowser
- `PoemEditor`: create and edit, automatic stress checkbox
- `PoemPage`: header, tabs, move and delete; owns the poem, associations,
  recordings and one audio player
- `PoemText`: stanzas with per-stanza speech, words without stress are dotted,
  clicking a word opens `StressPicker`
- `LearnView`: stage strip, one exercise per mode, reveal with space, grades
  with 1–4, reloads on `409`
- `PicturesView` + `Sketch` (`SketchCanvas` on a canvas with pointer events,
  `DrawingView` as SVG)
- `PoemAudio`: voice or character for the poem, MediaRecorder recordings
- `PoemSpeech`: `usePlayer` (previews played stanza after stanza), `useVoiceOptions`, `PlayButton`
- `lib/poetry.ts`: stanzas, words, stress helpers, `toSpeech`, `fadeMask`,
  `firstLetter`, `strokePath`; tested in `poetry.test.ts`

Errors appear in the page notice or inline under forms; speech errors under
the tabs.
