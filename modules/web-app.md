---
id: web-app
type: module
title: web (React UI)
summary: React 19 + TypeScript + Vite SPA served by the gateway; own router (lib/route.ts), one API client (lib/api.ts) sending X-Timezone and handling 401; lazy KaTeX, highlight.js, CodeMirror in shadow DOM.
tags: [module, web, react, frontend]
related: [system-overview, browser-testing-without-google, stale-docs]
sources: [web/src/App.tsx, web/src/lib/route.ts, web/src/lib/api.ts, web/src/components/CodeEditor.tsx, web/src/lib/fonts.ts, web/package.json]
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
- Only talks to the gateway origin; CSP is set in `infra/gateway/Caddyfile` (`'self'`, plus Google Fonts since 2026-11-29, uncommitted).
- UI wording: «картки» for the section, «набір/набори» for a deck, top nav картки · реєстр · бібліотека · ШІ; nav hidden on home.
- Fonts are a user preference in localStorage `mneme.font*`; defaults Geologica (text) and Playfair Display (headings).

## Status
HEAD 9fdf879 plus uncommitted font-picker work (7 files) on 2026-11-30. `README.md` (pages) and
`DESIGN.md` (sky theme: the second `:root` block in `styles.css` overrides the first emerald tokens)
were rewritten on 2026-11-30.
Checks: `task test`, `npm run typecheck`, `task build`.
