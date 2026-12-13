---
id: adr-0032-one-database-schema-per-group
type: adr
title: One database, one schema per group
summary: All data lives in Postgres database mneme with schemas users, cards, drive, billing, assistant, admin; each group gets a pool with search_path set to its schema; migrations stay per module.
tags: [decision, postgres, data]
related: [adr-0004-database-per-service, adr-0031-modular-monolith, adr-0028-audit-events-in-kit, invariants]
sources: [infra/postgres/provision.sql, infra/postgres/migrate.sh, internal/mneme/mneme.go::SchemaURL, kit/pgtest/pgtest.go]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
decision: accepted
---
# ADR-0032: One database, one schema per group

Date: 2026-12-13 · Decision: accepted · Deciders: project owner

## Context
With one binary ([ADR-0031](ADR-0031-modular-monolith.md)) six databases and six roles meant six
connection settings and no gain. The isolation that mattered was per module tables and migrations.

## Decision
- One database `mneme`, one role `mneme`, schemas `users`, `cards`, `drive`, `billing`,
  `assistant`, `admin` (`infra/postgres/provision.sql`).
- `MNEME_DATABASE_URL` is the only database setting; the root opens one pool per group with
  `search_path=<schema>` (`SchemaURL`). SQL stays unqualified, so modules do not know the schema.
- Migrations: one migrations table per module inside its group's schema
  (`<module>_schema_migrations`), all applied by one compose job running `infra/postgres/migrate.sh`.
- `audit_events` exists in every group schema except `admin`; each group writes its own.
- Still no foreign keys across modules or schemas.

## Consequences
- Backups and local resets cover one database.
- A cross-schema query is now possible but is a review-blocking mistake, like importing another group.
- Integration tests already run each module in a throwaway schema (`kit/pgtest`), one URL for all.
- The 2026-12-13 move copied each old database into its schema with the migration tables, so
  `migrate up` reported no change; the old databases still sit in the dev volume.

## Alternatives considered
- One schema for everything — table names collide (`users`, `events`) and module ownership blurs.
- Keep six databases — no benefit inside one process.

## Revisit when
A group is split out of the monolith again.
