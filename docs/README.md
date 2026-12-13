# mneme docs

Business and code context for mneme, written so that a person or an AI agent
can change a feature without first reverse-engineering it. Code-level details
that belong to one group stay in that group's README (`internal/<group>/README.md`);
these docs explain what a feature is for, how it flows across groups and where
it lives in code.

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
| [registry](features/registry/FEATURE.md) | sharing and publishing decks, listing plugins, copies |
| [library](features/library/FEATURE.md) | personal file storage, quotas, the library page |
| [billing](features/billing/FEATURE.md) | plans, subscriptions, test payments, limits for storage and AI |
| [admin](features/admin/FEATURE.md) | admin console: everything about one user, actions with a reason, audit events |
| [ai-agents](features/ai-agents/FEATURE.md) | MCP server, OAuth and personal tokens, AI lock, SKILL.md |
| [assistant-chat](features/assistant-chat/FEATURE.md) | one chat that does deck work on request and triages reports for developers |

## Code layout

One repository, one Go module (`github.com/aretedu/mneme`) and one binary,
`cmd/mneme`: a modular monolith. Each product area is a group under
`internal/<group>/` with its modules under `internal/<group>/<module>/`.

| folder | what |
| --- | --- |
| `cmd/mneme` | the binary: runs the app, or `mneme admin grant\|revoke` |
| `internal/mneme` | root config, one pool per schema, cross-group adapters, root router |
| `internal/users` | accounts, sign-in, sessions, agent access (OAuth, tokens) |
| `internal/cards` | decks, folders, cards, plugins, review, registry, import/export |
| `internal/drive` | files and quotas, the only S3 client |
| `internal/billing` | plans, subscriptions, payments, entitlements |
| `internal/assistant` | MCP server, SKILL.md, assistant chat, AI usage |
| `internal/admin` | admin console and its journal |
| `kit` | shared Go infrastructure: bootstrap, HTTP, Postgres, telemetry, S3, audit, safe fetch, AI clients |
| `web` | the React app |
| `infra` | compose stack, Caddy gateway, Postgres provisioning and migrations, observability, seed data |
| `attic` | `audio` and `poetry`, shelved since 2026-12-12: not built, not deployed, not documented here |

Groups never import each other: a group declares the ports it needs and
`internal/mneme` implements them over the other groups. One Postgres database
`mneme` holds a schema per group.

All HTTP traffic enters through the Caddy gateway in `infra`. The gateway
authenticates the session (or an agent token for `/mcp`) at the users group's
`/auth/*` endpoints and passes `X-User-ID` to the app; group handlers never see
cookies or tokens.

## Writing rules

- English only, plain sentences, no marketing.
- Describe behaviour that exists in code; mark plans as plans.
- Paths are relative to the repo root (`internal/cards/...`).
- When a feature changes, update its folder in the same batch of commits.
- `entry-points.json` follows the schema in `features/_template/entry-points.json`.
