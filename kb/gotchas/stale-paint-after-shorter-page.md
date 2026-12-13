---
id: stale-paint-after-shorter-page
type: gotcha
title: Part of the previous page stays painted after navigation
summary: Leaving a scrolled long page for one shorter than the viewport left a strip of the old page under the panel; keep body ≥100dvh and reset scroll through Lenis.
tags: [gotcha, web, css, scroll]
related: [web-app]
sources: [web/src/styles.css, web/src/lib/smoothScroll.ts::startSmoothScroll, web/src/lib/route.ts::setScrollReset, web/src/lib/layout.test.ts]
status: active
confidence: inferred
last_verified: 2026-12-12@59b09f5
---
**Symptom:** after scrolling the home page and opening the registry, a fragment of home (the «Незабаром» heading, tile edges) stays visible below the panel; it is not in the DOM and does not react to style changes.

**Cause:** the SPA swaps a page taller than the viewport for one shorter than it while the scroll jumps to 0. The body ended above the viewport bottom, so the area below it had no box of ours to repaint and Chromium kept a stale tile there. Navigation also reset scroll with `window.scrollTo` behind Lenis, so the two could disagree. Reproduced in about half of fresh loads; never after the fix.

**Fix:** `body { min-height: 100dvh }` in the sky layer of `styles.css`; `navigate` resets scroll through the hook that `startSmoothScroll` registers (`lenis.scrollTo(0, { immediate: true, force: true })`).

**Detect earlier:** `layout.test.ts` fails if body loses `min-height: 100dvh`. In the browser: scroll a long page to the bottom, open a short one, look below the panel.
