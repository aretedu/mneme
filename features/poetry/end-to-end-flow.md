# End-to-end flow

## Create a poem

1. `/poems/new` (PoemEditor) → `POST /api/poetry/poems` with `autoStress`.
2. Gateway → `forward_auth` to users → poetry with `X-User-ID`.
3. poems `Service.Create` normalizes the text (`verse.Normalize`), checks
   limits and the folder, then asks the `Stresser` port (stress module) to
   apply unambiguous marks; a failure there keeps the text as is.
4. Row in `poems` with derived `first_line`, `stanzas`, `lines`, `version = 1`.
5. The response carries the text and `stanzaKeys`; the client navigates to
   `/poem/<id>`.

## Fix a stress mark

1. PoemText: click a word → StressPicker → `POST /api/poetry/stress/lookup`
   shows dictionary variants.
2. Choosing a vowel rewrites that word in the text and sends
   `PUT /api/poetry/poems/{id}` with the current `version`.
3. poems `Service.Update` saves and runs change hooks: learning deletes
   progress of stanza keys that no longer exist, associations re-anchor.

## Learn

1. `/poem/<id>/learn` → `GET /api/poetry/poems/{id}/learning`.
2. learning `Service.Lesson` asks the bridge for stanzas (poem text + which
   stanzas have attached drawings), reads `stanza_progress` and returns the
   stanza states and the next step (`domain.Next`).
3. The user grades → `POST .../learning/answers {stanzaKey, mode, grade}`.
4. The repository locks the poem (advisory lock) and the progress row, the use
   case checks that `mode` is still current (`409` otherwise), moves the stage
   or applies SM-2, writes `learning_log` in the same transaction.

## Draw an association

1. `/poem/<id>/pictures` → SketchDialog → `POST .../associations
   {lineStart, lineEnd, drawing}`.
2. associations validates the drawing and range, stores the line keys as the
   anchor.

## Record oneself

1. `/poem/<id>/audio` → MediaRecorder (webm or ogg) → `POST
   .../recordings?durationMs=&stanzaKey=` with the raw audio body.
2. recordings checks the poem, magic bytes and limits, stores the file in drive
   (`FileService/UploadFile`, service `poetry`) and the row in `recordings`;
   if the row fails the file is deleted again.
3. Playback uses `/api/drive/files/{fileId}/content`.

## Listen

The web app sends each stanza, with stress marks turned into `+`, to
`POST /api/audio/preview` with the poem's voice and plays the returned audio
stanza after stanza. Nothing is stored: every listen synthesizes again
(per-card speech and stored clips were removed from audio on 2026-11-29).

## Delete

- Poem: delete hooks remove recordings (and their drive files), associations
  and progress, then the poem row.
- Account: users calls `mneme.poetry.v1.UserDataService/DeleteUserData`.
