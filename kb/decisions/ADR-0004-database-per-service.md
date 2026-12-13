---
id: adr-0004-database-per-service
type: adr
title: Database per service, migrations per module
summary: Each service has its own Postgres database and role; each module owns its tables and its own migrations table, with no foreign keys across modules.
tags: [decision, postgres, data]
related: [system-overview, invariants, adr-0005-modules-never-import-each-other, adr-0032-one-database-schema-per-group]
sources: [kb/decisions/ADR-0032-one-database-schema-per-group.md, fb32ebb]
status: superseded
confidence: verified
last_verified: 2026-12-13@fb32ebb
decision: superseded
---
# ADR-0004: Database per service, migrations per module

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Context
Services must be deployable and migratable independently; modules inside a service may later be
split out (the registry was expected to become its own service).

## Decision
`infra/postgres/init` and the `postgres-provision` job create one database and role per service
(password = name locally). Each module reads its own `MNEME_<MODULE>_DATABASE_URL` and keeps
`<module>_schema_migrations`; compose runs one `migrate/migrate` job per module.

## Consequences
- Cross-module integrity is enforced in code (delete hooks), not by FKs; deck deletion is not one transaction across modules.
- A module can move to another database by changing one URL.

## Revisit when
Cross-module consistency bugs appear that hooks cannot fix.
