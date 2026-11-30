# Integration points

- gateway: `@poetry path /api/poetry/*` → `poetry:8080` behind `signed_in`.
- drive → poetry: `mneme.drive.v1.FileOwnerService/ReleaseFiles` before a user
  deletes a recording file in the library; drive must list `poetry` in
  `MNEME_OWNERS_GRPC_TARGETS`, otherwise uploads are refused.
- poetry → drive: `FileService` upload and delete through `drive/client` with
  service name `poetry`.
- users → poetry: `mneme.poetry.v1.UserDataService/DeleteUserData`
  (`MNEME_POETRY_GRPC_TARGET`); a failure stops account deletion.
- web → audio: `POST /api/audio/preview` per stanza with `+` stress marks;
  nothing is stored, the text limit is `MNEME_SPEECH_MAX_PREVIEW_RUNES` (300).
- web → drive: recording playback via `/api/drive/files/{id}/content`
  (CSP `media-src 'self' blob:`).
- Inside poetry: poems `OnChange` → learning `PoemChanged` (stanza keys),
  associations `PoemChanged` (re-anchor); poems `OnDelete` → recordings,
  associations, learning; learning reads stanzas and attached drawings
  through the app bridge.
