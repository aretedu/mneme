---
id: stress-dictionary-license
type: gotcha
title: Stress dictionary has no license file
summary: poetry downloads lang-uk/ukrainian-word-stress-dictionary at build from a pinned commit; its repo has no license file, so its terms must be cleared before production.
tags: [gotcha, poetry, licensing]
related: [adr-0026-shelve-poetry-and-clean-audio-traces, poetry-service, adr-0017-poetry-scope-cuts, pending-platform-work]
sources: [attic/poetry/README.md, attic/poetry/scripts, attic/poetry/Dockerfile]
status: deprecated
confidence: verified
last_verified: 2026-11-30@6ed5349
---
**Symptom:** none at runtime; a legal risk at launch.

**Cause:** upstream has no license file; data is based on «Словники України».

**Fix:** clear the terms with the authors or replace the source before production; never commit the dictionary file.

**Detect earlier:** part of the production checklist in [pending-platform-work](pending-platform-work.md).
