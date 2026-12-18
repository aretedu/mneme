---
id: glossary
type: glossary
title: mneme ubiquitous language
summary: Ubiquitous language per bounded context (code name, Ukrainian UI word, meaning), overloaded words like token, user and plan, and words to avoid.
tags: [glossary, ddd, ubiquitous-language]
related: [context-map, system-overview, cards-context, users-context, drive-context, billing-context, assistant-context, admin-context]
sources: [internal/cards/decks/domain/deck.go, internal/cards/decks/domain/visibility.go, internal/cards/review/domain/grade.go, internal/cards/review/domain/settings.go, internal/billing/subscriptions/domain/subscription.go, internal/users/agents/domain/domain.go, internal/assistant/concierge/domain/domain.go, internal/admin/journal/domain/journal.go, web/src]
status: active
confidence: verified
last_verified: 2026-12-17@e6eea7e
---
# Ubiquitous language

One word has one meaning inside one bounded context ([context-map](domain/context-map.md)).
Columns: the name in code, the word in the Ukrainian UI ("—" when the UI has none), the meaning.

## Rules

- Code, READMEs and kb use the code name; the UI uses the Ukrainian word.
- A word with two meanings is always qualified: "session token", "agent token", "model tokens".
- A rename changes code, UI, this table and the context canvas in one batch of commits.
- Avoid: «колода» (since 2026-11-29 it is «набір»); "service" for a group (one binary since
  2026-12-13); "deck JSON" (say deck document); "delete" for retire (a retired card stays);
  "subscription" for Free (Free has no subscription row).

## Overloaded words

| word | context | meaning |
|---|---|---|
| token | users (identity) | session token: random cookie value, only its SHA-256 is stored |
| token | users (agents) | agent token: personal token or OAuth access/refresh token, scope read or write |
| token | assistant (usage) | model tokens: input and output tokens of one model call, priced in micro-dollars |
| share token | cards (decks) | random part of a shared deck link; a new one revokes the old link |
| user | users | account: identity, role, block state |
| user | cards | owner of decks and cards; author for people who copy; learner in review |
| user | drive | owner of files and of a quota |
| user | billing | subscriber; no subscription row means Free |
| user | admin | target user of an admin action or view |
| plan | billing | Free, Plus or Pro with limits and prices |
| plan | cards (transfer) | `PlanDocument`: dry run of a deck document, then `ApplyDocument` |
| session | users (identity) | sign-in session; a review sitting is a «review pass» |
| library | drive + cards (plugins) | UI «бібліотека»: the user's files with quota, plus installed plugins |

## Cards: authoring

| code | UI | meaning |
|---|---|---|
| deck (`decks.Deck`) | набір | named set of cards of one user; may sit in a folder; carries visibility, origin, AI lock |
| folder (`decks.Folder`) | тека | nesting for decks, at most 6 levels, no cycles, only an empty one can be deleted |
| card (`cards.Card`) | картка | belongs to exactly one deck; a front and a back side; at most one photo |
| side, document (`content.Document`) | — | `{"blocks":[...]}`: paragraphs of text and inline plugin nodes, plus block plugin nodes |
| plugin | плагін | extension rendered from params; built-ins: math, code, cloze |
| manifest (`plugins.Manifest`) | — | plugin id, version, parameter fields (string, text, integer, number, boolean, enum), hooks |
| plugin node | — | `{"type":"plugin","plugin","version","params"}`, validated against the manifest |
| installed | — | per-user choice to use a plugin; built-ins count as installed until removed |
| photo (`cards.Image`) | фото | the one picture of a card, a drive file re-encoded to at most 1600 px |
| AI lock (`ai_locked`) | «Не змінюється ШІ» | agents may only read the deck; only people toggle it |

## Cards: learning (review)

| code | UI | meaning |
|---|---|---|
| review | повторення | showing due and new cards and recording answers |
| queue | — | due cards plus new cards up to the daily limit (default 20) |
| new card | нова картка | a card without review state |
| due (`DueAt`) | — | the moment a card should be shown again |
| grade | «не знаю», «знаю» | again, hard, good, easy; the UI offers again and good |
| review state (`review.State`) | — | per user and card: ease, interval, repetitions, lapses, stability, difficulty, streak, due, retired |
| review log (`review.LogEntry`) | — | append-only record of one answer with algorithm and resulting state |
| lapse | — | again on a card that had been learned |
| streak | — | good answers in a row; again resets it |
| retire (`RetiredAt`) | вивчена | a card leaves the daily queue after `retireAfter` good answers in a row; it stays in the deck |
| restore | повернути в повторення | undo retire |
| review pass (`review.Session`) | повторення | the saved order of cards being reviewed in one deck, resumed on any visit; kind `due` or `round`; not a sign-in session |
| round | перевірити ще | a pass over every card of the deck, seen ones oldest review first, then new ones |
| undo step (`review.Step`) | скасувати (↶) | one answer of a pass with the card's state before it; undo restores it and deletes the log entry |
| restart | почати знову | take back every answer of the pass and start it again |
| split | розділити набір | turn one deck into parts of N cards: the deck keeps the first, the rest become new decks |
| recall | — | a retired card unseen for 30 days returns to the due queue, a few per day |
| repeat | — | a card answered again or hard comes back three cards later in the same pass |
| algorithm, scheduler | алгоритм повторення | `auto` (config default), `fsrs`, `sm2`, `leitner`; chosen per deck |
| deck settings (`review.Settings`) | — | algorithm, retireAfter (0 = never, at most 20), retention |
| retention | — | FSRS target chance to recall, 0.70 to 0.97, default 0.90 |
| stability, difficulty | — | FSRS memory model of a card |
| ease | — | SM-2 factor, starts at 2.5, never below 1.3 |
| box | — | Leitner step of 1, 3, 7, 14, 30, 60, 120 or 240 days |
| day | сьогодні | the learner's day in the browser zone sent as `X-Timezone` |

## Cards: sharing (registry) and transfer

| code | UI | meaning |
|---|---|---|
| visibility | доступ | `private` «приватний», `shared` «за посиланням», `public` «публічний» |
| registry | реєстр | public catalog of decks and plugins |
| publish (`PublishedAt`) | — | a public deck is listed in the registry |
| copy | копіювати | independent private copy of a shared or public deck; review progress is not copied |
| origin (`decks.Origin`) | — | source deck and first author, kept through copies of copies |
| copies | копій | how many times a deck was copied |
| author | — | display name of the origin author, from users |
| deck document | JSON | `{"format":"mneme-deck","version":1,...}`: import, export, JSON editor, MCP |
| document version | — | ETag of a deck document; a write with a stale `If-Match` gets 412 |

## Users: identity and access

| code | UI | meaning |
|---|---|---|
| account (`accounts.User`) | акаунт | display name, avatar, role, block state |
| identity (`accounts.Identity`) | — | Google provider and subject linked to one account; the only place with the email |
| sign-in | увійти, вийти | Google OIDC with PKCE, state and nonce; no own passwords |
| session (`identity.Session`) | сесія | HttpOnly cookie session |
| role | адмін | `user` or `admin`; admin is granted only by `mneme admin grant` |
| blocked | заблокований | refused at sign-in, session check and agent check |
| agent | ШІ-агент (page «ШІ», linked from the home page) | an external AI client working through MCP |
| personal token (PAT) | персональний токен | `mneme_pat_...` made by the user for an agent |
| OAuth client | — | an agent app registered with at most 10 redirect URIs |
| scope | — | `read` or `write` (OAuth `decks:read`, `decks:write`) |
| principal | — | user, scope and token id of an authenticated agent |
| account deletion | видалити акаунт | erases the user's data in every group, then the account |

## Drive: files

| code | UI | meaning |
|---|---|---|
| file (`files.File`) | файл | owner, owning group, name, content type, size, object key |
| owning group (`service`) | — | the group that stores the file and must release it; only `cards` today |
| quota | сховище | storage limit from the plan; 128 MiB on Free |
| usage (`files.Usage`) | — | used bytes, quota bytes, number of files |
| release | — | the owning group drops its references before drive deletes a file |
| object key | — | key of the object in bucket `mneme-drive` |

## Billing

| code | UI | meaning |
|---|---|---|
| plan (`PlanID`) | план | `free`, `plus`, `pro` |
| limits, entitlements | — | `StorageBytes` and `AIDailyMicros` that drive and assistant obey |
| subscription | підписка | paid plan of a user: `active`, `past_due` or `ended` |
| period | період оплати | `month` or `year` |
| checkout | оплата | one attempt to buy: `open`, `paid`, `failed`, `expired` |
| payment | оплата | `checkout` or `renewal`; `pending`, `succeeded`, `failed` |
| renewal | — | charge of the saved method at period end; failures retry after 1, 3, 5 days, then `ended` |
| next plan | — | downgrade or shorter period scheduled for the period end |
| cancel, resume | скасувати підписку | keep the plan until the period end, or undo that |
| quote | — | price, credit and amount to pay before a plan change (`POST /api/billing/quote`) |
| provider | тестова оплата | external payment system behind a port; a fake one today |
| method | — | saved payment method token at the provider |

## Assistant

| code | UI | meaning |
|---|---|---|
| conversation | розмова | one of a user's independent chat threads with a title; the assistant page lists them, the popover switches between them |
| classification | — | Jev scores: route, tone, social, injection, severity; shown to the model as a route hint |
| route | — | `ui_bug`, `business_blocked`, `edge_case`, `request`, `feedback`, `noise`, `small_talk` |
| action log (`Message.Actions`) | — | what the assistant changed in one reply, with deck ids; the model sees it, people do not |
| lookup | — | the chat model's Wikipedia search tool (uk or en) |
| pending action | — | a destructive deck action that waits for approve or cancel and expires |
| report | — | `ui_bug`, `edge_case`, `failed_task`, `feedback` for developers; `new`, `seen`, `fixed`, `wontfix` |
| gate | — | Jev check: injection before the model, call gate before a write, reply gate before a reply |
| AI budget | ШІ на сьогодні | daily model cost allowed by the plan; people see only the percent |
| AI call (`usage.Call`) | — | one priced model call: model, feature, tokens, micro-dollars |
| MCP | — | the server agents use to read and edit decks |
| SKILL.md | — | public instructions for agents, served at `/skill/` |

## Admin

| code | UI | meaning |
|---|---|---|
| console | Адмінка | `/api/admin/*`: everything about one user |
| action (`journal.Action`) | — | an admin change with a reason of 3 to 500 characters; outcome `pending`, `ok`, `failed` |
| view (`journal.View`) | — | an admin opened a section of a user's data |
| journal | Дії адмінів | the admins' record; outlives the account with a name snapshot |
| audit event | — | the user's own trail in each group schema; deleted with the account |
| visitor (`visits.Visitor`) | відвідувач | one browser, known by the `mneme_visitor` cookie; a guest until it signs in |
| page view (`visits.View`) | перегляд | one SPA route opened, with IP, country and referrer |
| guest | гість | a visitor never linked to an account |
