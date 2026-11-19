# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | editing, stress picking, exercises, drawing, recording, playback order | decide learning stages or store progress locally |
| gateway | routes `/api/poetry/*` to poetry behind `forward_auth` | let client `X-User-ID` through |
| poetry | poems, stress dictionary, learning state, drawings, recordings metadata | talk to S3, synthesize speech |
| audio | speech for stanzas (`/api/audio/speech`), voices and characters | know about poems beyond the subject string |
| drive | recording files, quota, `ReleaseFiles` call back to poetry | delete poetry rows itself |
| users | calls `DeleteUserData` on account deletion | read poetry data |
| cards, assistant | nothing | — |
