---
id: stale-docs
type: gotcha
title: Docs drift after removals and redesigns
summary: Removals and redesigns tend to leave web README, DESIGN.md and docs/features behind; fixed on 2026-11-30, re-check with the rg command after every removal.
tags: [gotcha, docs]
related: [docs-repo, web-app, adr-0015-audio-lessons-only]
sources: [web/README.md, web/DESIGN.md, docs/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@ffb024c
---
**Symptom:** a doc mentions zip/csv/tsv/yaml import, the `voice` plugin, speak buttons, `/api/audio/speech`
or stored clips, «колода», Alumni Sans/Golos fonts, `GridBackground`, or the 3D drum list.

**Cause:** the removals of 2026-11-17 (formats) and 2026-11-29 (voice, clips, drum, fonts, «набір» naming)
updated code and READMEs of the services but not `web/README.md`, `web/DESIGN.md` and several files in
`docs/features/` (cards-and-plugins, audio entry points, poetry listening flow).

**Fix:** done on 2026-11-30, again on 2026-12-12 when audio and poetry were shelved. When removing a feature, grep web and docs in the same batch.

**Detect earlier:** from the workspace root
`rg -n -i 'voice plugin|speak button|/api/audio/speech|clip|колод|GridBackground|Alumni|zip|csv|yaml' web/README.md web/DESIGN.md docs/`
should print only historical notes (dates of removal).
