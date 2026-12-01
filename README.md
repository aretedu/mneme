# mneme docs

Business and code context for mneme, written so that a person or an AI agent
can change a feature without first reverse-engineering it. Code-level details
that belong to one repository stay in that repository's README; this repo
explains what a feature is for, how it flows across services and where it
lives in code.

## Layout

```
features/
  _template/            the ten files every feature has, with what goes in each
  <feature>/
    FEATURE.md                  what it is and why it exists
    business-context.md         users, rules, limits, decisions
    end-to-end-flow.md          the main flows step by step
    entry-points.json           where the code starts, machine readable
    per-app-responsibility.md   what each app does for this feature
    backend-structure.md        modules, ports, adapters, endpoints
    frontend-structure.md       pages, components, client libraries
    data-model.md               tables, documents, invariants
    integration-points.md       how it touches other features
    known-gotchas.md            traps, non-obvious behaviour, open issues
```

## Features

| feature | in short |
| --- | --- |
| [auth](features/auth/FEATURE.md) | Google sign-in, sessions, accounts, account deletion |
| [decks-and-folders](features/decks-and-folders/FEATURE.md) | decks, nested folders, the deck browser |
| [cards-and-plugins](features/cards-and-plugins/FEATURE.md) | cards as block documents, plugins (math, code, cloze), photos |
| [review](features/review/FEATURE.md) | spaced repetition (FSRS, SM-2, Leitner), retiring learned cards, statistics |
| [deck-document](features/deck-document/FEATURE.md) | the mneme-deck JSON: import, export, the JSON editor |
| [registry](features/registry/FEATURE.md) | sharing and publishing decks, plugins and characters, copies |
| [library](features/library/FEATURE.md) | personal file storage, quotas, the library page |
| [billing](features/billing/FEATURE.md) | plans, subscriptions, test payments, limits for storage and AI |
| [audio](features/audio/FEATURE.md) | audio lessons, voice characters |
| [poetry](features/poetry/FEATURE.md) | poems, stress marks, staged learning, drawn associations, own recordings (hidden in the UI) |
| [ai-agents](features/ai-agents/FEATURE.md) | MCP server, OAuth and personal tokens, AI lock, SKILL.md |
| [editor-assistant](features/editor-assistant/FEATURE.md) | Gemini chat that edits a deck document with the user |
| [assistant-chat](features/assistant-chat/FEATURE.md) | one chat that does deck work on request and triages reports for developers |

## Repositories

| repo | what |
| --- | --- |
| `kit` | shared Go infrastructure: service bootstrap, HTTP, gRPC, Postgres, telemetry, S3, safe fetch |
| `ai` | model clients behind small interfaces: Jev, Claude, Gemini, test fakes |
| `contracts` | gRPC APIs between services |
| `users` | accounts, sign-in, sessions, agent access (OAuth, tokens) |
| `cards` | decks, folders, cards, plugins, review, registry, import/export |
| `drive` | files and quotas, the only S3 client |
| `audio` | speech synthesis for lessons and previews, characters, audio jobs |
| `poetry` | poems, stress dictionary, learning, associations, recordings |
| `assistant` | MCP server, SKILL.md, Gemini editor assistant, assistant chat |
| `web` | the React app |
| `infra` | compose stack, Caddy gateway, observability, seed data |

All HTTP traffic enters through the Caddy gateway in `infra`. The gateway
authenticates the session (or an agent token for `/mcp`) with `users` and
passes `X-User-ID` to the services; services never see cookies or tokens.

## Writing rules

- English only, plain sentences, no marketing.
- Describe behaviour that exists in code; mark plans as plans.
- Paths are relative to the workspace root (`cards/internal/...`).
- When a feature changes, update its folder in the same batch of commits.
- `entry-points.json` follows the schema in `features/_template/entry-points.json`.
