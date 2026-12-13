---
id: go-mod-tidy-ignores-go-work
type: gotcha
title: go get and go mod tidy ignore go.work replaces
summary: go get or go mod tidy fail to resolve unpublished mneme-kit or mneme-contracts; run them with a temporary go mod edit -replace and GOWORK=off, then drop the replace.
tags: [gotcha, go, build]
related: [adr-0001-polyrepo-with-go-work]
sources: [go.work]
status: active
confidence: inferred
last_verified: 2026-11-30@967e78e
---
**Symptom:** `go mod tidy` or `go get` in a service tries to download `github.com/aretedu/mneme-kit v0.0.0` and fails.

**Cause:** replaces in `go.work` apply to builds but not to module maintenance commands; the modules are not published.

**Fix:** `go mod edit -replace=github.com/aretedu/mneme-kit=../kit` (and contracts, drive as needed),
run with `GOWORK=off`, then `go mod edit -dropreplace=...` before committing.

**Detect earlier:** CI `go mod tidy -diff` once repos are published; locally `git diff go.mod` must show no replace.
