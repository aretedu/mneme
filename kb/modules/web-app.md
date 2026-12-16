---
id: web-app
type: module
title: web (React UI)
summary: React 19 + TypeScript + Vite SPA served by the gateway; own router (lib/route.ts), one API client (lib/api.ts) sending X-Timezone and handling 401; lazy KaTeX, highlight.js, CodeMirror in shadow DOM.
tags: [module, web, react, frontend]
related: [system-overview, browser-testing-without-google, stale-docs]
sources: [web/src/App.tsx, web/src/lib/route.ts, web/src/lib/api.ts, web/src/components/CodeEditor.tsx, web/DESIGN.md, web/package.json]
status: active
confidence: verified
last_verified: 2026-11-30@9fdf879
---
# web (React UI)

Responsibility: the whole UI, in Ukrainian. Built into the gateway image; `task dev` runs Vite on
:5173 proxying `/api` and `/auth` to the gateway (set `MNEME_PUBLIC_ORIGIN=http://localhost:5173` in infra `.env`).

## Structure
- `src/lib/route.ts`: hand-written router (`parseRoute`), pages home, decks, deck/<tab>, registry,
  library, shared/<token>, agents, assistant, reports, billing, connect; no poem or audio pages since 2026-12-12.
- `src/lib/api.ts`: every request goes through one `send` that adds `X-Timezone` and calls `onUnauthorized` on 401.
- `src/lib/*.ts` hold pure logic with vitest tests next to them; `src/components/*.tsx` hold views.
- `CodeEditor.tsx` mounts CodeMirror 6 inside a shadow root (CSP: no inline styles in the document).
- `deckSchema.ts` mirrors the server deck validation by hand.

## Invariants
- Only talks to the gateway origin; CSP is set in `infra/gateway/Caddyfile` (`'self'`, plus Google Fonts since 2026-11-29, unused since the font picker went away on 2026-12-16).
- UI wording: «картки» for the section, «набір/набори» for a deck, top nav картки · реєстр · бібліотека · асистент on every page, home included.
- Fonts are fixed by `web/DESIGN.md`: Inter for text, Manrope for headings, IBM Plex Mono for code; no runtime font picker.

## Status
Restyled on 2026-12-16 (uncommitted) to the porcelain-stage, action-blue style in `DESIGN.md`:
every page opens like the home page, the assistant got a composer and ask-mode menu; the sky theme,
glass, drum scroll and font picker were removed.
Checks: `task test`, `npm run typecheck`, `task build`.
