---
id: contracts
type: module
title: contracts (mneme-contracts)
summary: All gRPC APIs between services: buf v2 protos in proto/mneme/<service>/v1, generated Go committed in gen/go; versioned packages, never renumber fields.
tags: [module, contracts, grpc, proto]
related: [adr-0003-grpc-between-services, account-deletion-flow, file-storing-service]
sources: [contracts/README.md, contracts/buf.yaml, contracts/buf.gen.yaml, contracts/proto/mneme]
status: active
confidence: verified
last_verified: 2026-11-30@04e950f
---
# contracts (mneme-contracts)

Responsibility: the only place gRPC APIs are defined. The table of services, owners and callers is
in `contracts/README.md`.

## Invariants
- Packages are versioned (`v1`); fields are never renumbered or reused; breaking changes go to `v2`.
  Check: `task breaking` (buf breaking against main), `task lint`.
- Generated code in `gen/go` is committed and must match `buf generate` (CI `proto.yml` job `generated`).
- Every service holding user data exposes `<service>.v1.UserDataService/DeleteUserData`.
- Every service storing files in drive implements `mneme.drive.v1.FileOwnerService/ReleaseFiles`.
- Proto files carry no comments (project rule); explanations go to the README.

## Status
NATS event schemas will live here once events exist; none yet. Not tagged.
