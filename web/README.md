## web

The mneme UI: React + TypeScript + Vite. Talks only to the gateway from
[infra](../infra), which also builds this folder and serves it on
http://localhost. With hot reload Vite proxies `/api` and `/auth` to the gateway
(`MNEME_API`, default `http://localhost`), so the session cookie stays
first-party and no CORS is needed; set `MNEME_PUBLIC_ORIGIN=http://localhost:5173`
in the infra `.env` so sign-in returns to the dev server.

```
task install
task dev        # http://localhost:5173 with hot reload, needs `task infra:up` from the repo root
task test
task build
```

Sign-in goes through Google: the app asks
`/auth/status` on load, shows the sign-in screen when there is no session, and
returns to it whenever the API answers 401. The avatar menu signs out.

## pages

Routing is hand-written in `src/lib/route.ts`; every page has its own URL.

| path | what |
| --- | --- |
| `/` | home: the entry to the sections (the top section switch is hidden here) |
| `/decks`, `/decks/f/<folder>` | «картки»: folders and decks (sets, «набори») as tiles with breadcrumbs and drag and drop |
| `/deck/<id>[/review\|/stats]` | a deck: cards, review (a saved pass with undo and «почати знову», then «перевірити ще» rounds), statistics; ⚙ opens the settings: загальне, повторення, доступ, імпорт і експорт, json |
| `/registry` | «реєстр»: public decks and plugins to copy or install |
| `/library` | «бібліотека»: own files with the quota and installed plugins |
| `/shared/<token>` | a deck shared by link |
| `/agents`, `/connect/<id>` | «ШІ» (linked from the home page, not in the top bar): personal tokens, connected apps, the OAuth consent screen |
| `/assistant` | «асистент»: the chat that does deck work on request and passes problems to developers; the same chat opens from the round button in the bottom-right corner of every page |
| `/reports[?id=<id>]` | «Звернення»: reports from the chat, only for admins |

Poems and audio lessons are shelved (`attic/`): the home page shows
«Вірші» as «незабаром», and old `/poems` links go home.

Cards are block documents edited in `SideEditor` with plugins (math, code, cloze)
and rendered by `DocView` (KaTeX and highlight.js load on demand). A card can
carry one photo. Import and export use only the `mneme-deck` JSON document; the
json section edits the whole deck in CodeMirror (in a shadow root, for the CSP)
with a plan before applying. Copied decks
credit the original author. Design notes: [DESIGN.md](DESIGN.md).

The chat sends the page it was opened on (page kind and deck id only) and the
last five failed API calls of the last ten minutes (method, path with ids
replaced by `:id`, status) so reports carry context; `createApi` keeps that
log in memory.
