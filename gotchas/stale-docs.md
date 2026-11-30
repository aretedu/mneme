---
id: stale-docs
type: gotcha
title: Some docs describe removed features
summary: web README and DESIGN.md, the docs feature list and the poetry gotcha about audio clips predate 2026-11-29 removals and redesigns; trust code and ADRs over them.
tags: [gotcha, docs]
related: [docs-repo, web-app, adr-0015-audio-lessons-only]
sources: [web/README.md, web/DESIGN.md, docs/README.md, docs/features/poetry/known-gotchas.md]
status: active
confidence: verified
last_verified: 2026-11-30@ffb024c
---
**Symptom:** a doc mentions zip/csv/tsv/yaml import, the `voice` plugin, per-card speech or audio clips,
Alumni Sans/Golos fonts, `GridBackground`, or the drum card list.

**Cause:** removals on 2026-11-17 (formats) and 2026-11-29 (voice, clips, drum, fonts) did not update
`web/README.md`, `web/DESIGN.md`, `docs/README.md` (feature table lists voice) and
`docs/features/poetry/known-gotchas.md` (one clip per subject).

**Fix:** update those files in the next docs batch; until then prefer code, ADRs and module cards.

**Detect earlier:** `rg -n 'voice|clip|zip|csv|yaml|GridBackground|Drum|Alumni' web/README.md web/DESIGN.md docs/`.
