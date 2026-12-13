---
id: x-timezone-days
type: gotcha
title: Review days depend on X-Timezone
summary: Scripts and tests without the X-Timezone header see UTC days in review stats and new-card limits; an unknown zone name is a 400.
tags: [gotcha, review, http]
related: [cards-review]
sources: [web/src/lib/api.ts, internal/cards/README.md, docs/features/review/known-gotchas.md]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
**Symptom:** stats or the daily new-card count differ between the web and curl or a test.

**Cause:** "today" is computed in the IANA zone from `X-Timezone`; the web sends it on every request (`api.ts`), other clients usually do not.

**Fix:** send `X-Timezone: Europe/Kyiv` (or the zone under test) in scripts and tests.

**Detect earlier:** review handler tests with and without the header.
