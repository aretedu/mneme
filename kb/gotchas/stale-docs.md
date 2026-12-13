---
id: stale-docs
type: gotcha
title: Docs drift after removals and redesigns
summary: Removals and redesigns tend to leave web README, DESIGN.md and kb/features behind; fixed on 2026-11-30 and 2026-12-12, re-check with the rg command after every removal.
tags: [gotcha, docs]
related: [web-app, adr-0015-audio-lessons-only, code-conventions]
sources: [web/README.md, web/DESIGN.md, kb/features]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
**Symptom:** a doc mentions zip/csv/tsv/yaml import, the `voice` plugin, speak buttons, `/api/audio/speech`
or stored clips, «колода», Alumni Sans/Golos fonts, `GridBackground`, or the 3D drum list.

**Cause:** the removals of 2026-11-17 (formats) and 2026-11-29 (voice, clips, drum, fonts, «набір» naming)
updated code and READMEs but not `web/README.md`, `web/DESIGN.md` and several feature docs
(then in `docs/features/`, merged into `kb/features/` on 2026-12-13).

**Fix:** done on 2026-11-30, again on 2026-12-12 when audio and poetry were shelved. When removing a
feature, grep web and kb in the same batch.

**Detect earlier:** from the repo root
`rg -n -i 'voice plugin|speak button|/api/audio/speech|clip|колод|GridBackground|Alumni|zip|csv|yaml' web/README.md web/DESIGN.md kb/features/`
should print only historical notes (dates of removal).
