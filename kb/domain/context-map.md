---
id: context-map
type: architecture
title: Subdomains and context map
summary: DDD strategic view: core, supporting and generic subdomains, six bounded contexts (one per group and schema), their upstream/downstream patterns, external systems and cross-context events.
tags: [architecture, ddd, context-map, bounded-context]
related: [glossary, system-overview, invariants, ports-and-hooks, account-deletion-flow, adr-0031-modular-monolith, adr-0032-one-database-schema-per-group, cards-context, users-context, drive-context, billing-context, assistant-context, admin-context]
sources: [internal/mneme/bridges.go, internal/mneme/agent.go, internal/mneme/mneme.go, internal/users/users.go, internal/cards/cards.go, internal/drive/client, internal/drive/files/usecase/service.go, internal/assistant/assistant.go, internal/billing/subscriptions/usecase/ports.go, infra/gateway/Caddyfile]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Subdomains and context map

Words are defined in the [glossary](../glossary.md). Each context has a canvas in this folder.

## Subdomains (the problem)

| subdomain | kind | solved in |
|---|---|---|
| learning: when to show which card | core | cards (review) |
| authoring: rich cards from block documents and plugins | core | cards (decks, cards, plugins, content) |
| AI deck work: agents and the chat build and change decks | core | assistant, users (agents), cards (AI lock) |
| sharing: registry, links, copies with credit | supporting | cards (registry) |
| deck exchange: one JSON format for people and agents | supporting | cards (transfer) |
| files and quotas | supporting | drive |
| plans and entitlements | supporting | billing |
| support and moderation: reports, admin console | supporting | assistant (reports), admin |
| identity: sign-in, sessions, OAuth 2.1 | generic | users |
| payments | generic | billing `Provider` port, fake provider today |
| models, object storage, telemetry, audit | generic | `kit` (ai, objectstore, telemetry, audit) |

Effort goes to core; supporting stays simple but ours; generic is bought or wrapped behind a port.

## Bounded contexts (the solution)

| context | code | schema | canvas |
|---|---|---|---|
| Users (identity and access) | `internal/users` | `users` | [users-context](users-context.md) |
| Cards | `internal/cards` | `cards` | [cards-context](cards-context.md) |
| Drive | `internal/drive` | `drive` | [drive-context](drive-context.md) |
| Billing | `internal/billing` | `billing` | [billing-context](billing-context.md) |
| Assistant | `internal/assistant` | `assistant` | [assistant-context](assistant-context.md) |
| Admin | `internal/admin` | `admin` | [admin-context](admin-context.md) |

One group is one bounded context with one schema and one language. No group imports another:
on 2026-12-13 `rg 'aretedu/mneme/internal/<group>'` outside that group finds only `internal/mneme`.
`internal/mneme` is the context map in code: every adapter there translates one context's model
into the port another context declared.

Cards holds four modules with one shared language, but each keeps its own tables and its own
projection of a card (`review/usecase/ports.go::Card`, `registry/usecase/ports.go::Card`). Review
is the first candidate for a context of its own, once people learn decks they do not own.

## Relationships

U = upstream (its model wins), D = downstream.

| U → D | what flows | pattern | adapter |
|---|---|---|---|
| users → every group | user id and role | Published Language: `X-User-ID`, `X-User-Role`, set only by the gateway; D conform | `infra/gateway/Caddyfile`, `kit/auth` |
| users → billing, cards, assistant, drive | account deleted | U declares the hook, D implement `DeleteUserData` | `bridges.go::userData` |
| billing → drive, assistant | limits: storage bytes, AI micros per day | Customer/Supplier; D read through own ports and fall back to free defaults | `bridges.go::storagePlans`, `bridges.go::aiBudget` |
| drive → cards | store, read, delete files; `ErrQuota` | Open Host Service: the in-process `internal/drive/client` | `drive.Group.Client` |
| cards → drive | release files before drive deletes them | drive's `Owners` port, implemented by cards | `bridges.go::fileOwners` |
| users → cards | author display names | Anticorruption layer: registry's `Authors` port | `bridges.go::authors` |
| cards → assistant | deck operations; writes to AI-locked decks refused | Anticorruption layer on the assistant side (`internal/assistant/deckops`) | `agent.go::agentDecks` |
| cards → assistant | learning progress of a person: cards, due, recall, hardest cards (read only) | Assistant port `deckops.Learning` | `learning.go::agentDecks.Progress` |
| every group → admin | user overview, actions, audit lists | each group offers an admin port; admin conforms | `internal/mneme/admin*.go` |

Drive and cards depend on each other (files one way, release the other), so they change
together: a Partnership in practice. Keep the release port small.

## External systems

| external | context | pattern | where |
|---|---|---|---|
| Google OIDC | users | Anticorruption layer: `ExternalProfile` → account and identity | `internal/users/identity` |
| payment provider | billing | Anticorruption layer: `Provider` runs checkout, charges, webhooks; billing keeps the state machine | `internal/billing/subscriptions/usecase/ports.go::Provider` |
| Jev, Claude, Gemini | assistant | Anticorruption layer in `kit/ai`; Jev gate first ([ADR-0022](../decisions/ADR-0022-jev-first-gate.md)) | `kit/ai` |
| Wikipedia | assistant | Conformist: REST search and page summary as lookup data for the chat model ([ADR-0035](../decisions/ADR-0035-sonnet-leads-the-chat.md)) | `concierge/adapter/out/wiki` |
| RustFS (S3) | drive | Anticorruption layer: AWS SDK v2 in `kit/objectstore` | `kit/objectstore` |
| AI agents | assistant, users | Open Host Service + Published Language: MCP tools, SKILL.md, deck document | `internal/assistant/skill`, `internal/assistant/tools` |
| people moving decks | cards | Published Language: mneme-deck JSON ([ADR-0010](../decisions/ADR-0010-json-only-deck-format.md)) | `internal/cards/transfer/format` |

## Shared kernels

- `internal/cards/content` (the document model) inside cards only.
- `kit`: infrastructure with no product words; `kit/audit` puts `audit_events` in every schema but admin.

## Cross-context events

There is no event bus. An event is a hook call after the first commit
([hook-runs-after-commit](../gotchas/hook-runs-after-commit.md)), so handlers must be idempotent.

| event | raised by | handled by | mechanism |
|---|---|---|---|
| account deleted | users (accounts) | billing, cards, assistant, drive, then identity and agents | `accounts.OnDelete`, fixed order ([account-deletion-flow](../architecture/account-deletion-flow.md)) |
| file release requested | drive | the owning group | `Owners.Release` before the file row goes |
| plan changed | billing | drive, assistant | not pushed: they read entitlements on each check |

## Keeping it current

- A new call between groups: a port in the caller's `usecase`, an adapter in `internal/mneme`, a
  row in Relationships.
- A new group: a canvas here, rows in both tables, a glossary section
  ([new-group-checklist](../patterns/new-group-checklist.md)).
