---
id: new-group-checklist
type: pattern
title: Adding a module or a group
summary: Steps to add a group or module: layout, config in the root, schema and migrate line, route and Caddy prefix, ports in internal/mneme, deletion hook, kb feature and domain docs.
tags: [pattern, groups, checklist]
related: [context-map, glossary, account-deletion-flow, file-storing-group, infra-stack, adr-0031-modular-monolith, adr-0032-one-database-schema-per-group]
sources: [internal/mneme/mneme.go, internal/mneme/config.go, internal/mneme/bridges.go, infra/postgres/provision.sql, infra/postgres/migrate.sh, infra/gateway/Caddyfile, internal/users/users.go]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Adding a module or a group

## When
A new product area (a group, as billing and admin were) or a new module inside a group.

## How
1. Layout per [hexagonal-module-layout](hexagonal-module-layout.md); no code comments.
2. New module: add its config to the group `Config` with an env prefix, build it in the group's `New`,
   add its routes to the group `Handler`, a `run` line to `infra/postgres/migrate.sh`, its query
   paths to `sqlc.yaml` and its ports to `.mockery.yaml`.
3. New group: `internal/<group>/<group>.go`; embed its `Config` in `internal/mneme/config.go`;
   add the schema to `infra/postgres/provision.sql` and `Schema*` in `internal/mneme/mneme.go`;
   build it in `build` in dependency order; add its `Workers`.
4. Routes: a prefix in `internal/mneme/mneme.go::Routes.prefixes` and a matcher with
   `import signed_in` in `infra/gateway/Caddyfile`; CSP changes if the UI needs them.
5. Ports to other groups: declared in the consumer, implemented in `internal/mneme` ([ports-and-hooks](ports-and-hooks.md)).
6. Files: go through `internal/drive/client` ([file-storing-group](file-storing-group.md)).
7. User data: `DeleteUserData` on the group (data plus its `audit_events`), added to
   `internal/mneme/bridges.go::userData` before drive.
8. Admin console: a port in `internal/admin/console/usecase/ports.go` and an `admin<group>.go` adapter if admins need it.
9. Web section, a feature entry `kb/features/<feature>.md`, the group README, a module card here.
10. Domain docs: a canvas in `kb/domain/<group>-context.md`, rows in [context-map](../domain/context-map.md)
    (context, relationships, events) and a glossary section with the new words.

## Why
Each step was missed at least once or is easy to forget.

## Check
`task infra:up`, sign in, use the feature, delete a test account and confirm its rows are gone in `task infra:psql:mneme`.
