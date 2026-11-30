---
id: docker-parent-context
type: gotcha
title: Service images build from the parent folder
summary: Service Dockerfiles need the workspace root as build context and write their own go.work; a new kit/contracts/drive dependency must be added to Dockerfile.dockerignore.
tags: [gotcha, docker, build]
related: [adr-0001-polyrepo-with-go-work, new-service-checklist]
sources: [cards/Dockerfile, cards/Dockerfile.dockerignore, infra/compose.yaml]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
**Symptom:** `docker build` of a service fails with missing kit/contracts/drive packages, or works in compose but not from the repo.

**Cause:** until kit and contracts are published, Dockerfiles copy sibling repos and generate a `go.work`
inside the image; `Dockerfile.dockerignore` allowlists exactly the needed files (`drive/client/**`, `contracts/gen/**`, `kit/**/*.go`).

**Fix:** build with `task docker:build` (context = parent folder) or via compose; when a service starts using
another shared module, add it to the Dockerfile `COPY` lines, the generated go.work and the dockerignore.

**Detect earlier:** `task up` in infra rebuilds all images.
