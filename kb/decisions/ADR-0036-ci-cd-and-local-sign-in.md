---
id: adr-0036-ci-cd-and-local-sign-in
type: adr
title: Pull requests gate main, merges deploy, secrets live in GitHub, local sign-in is mocked
summary: main only through pull requests with strict required CI; every merge deploys to AWS through GitHub OIDC (images, tofu apply, smoke); app secrets come from GitHub; locally a mock OIDC replaces Google.
tags: [decision, ci, deploy, aws, github, auth, testing]
related: [adr-0033-aws-ecs-on-ec2-with-rds, adr-0006-google-only-sign-in, browser-testing-without-google, infra-stack, pending-platform-work]
sources: [.github/workflows/ci.yaml, .github/workflows/deploy.yaml, infra/aws/bootstrap/github.tf, infra/aws/tofu.sh, infra/aws/plan-summary.sh, infra/github/rulesets/main.json, infra/github/repos.json, infra/compose.yaml, infra/oidc/login.html, test/smoke/smoke.sh]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
decision: accepted
---
# ADR-0036: Pull requests gate main, merges deploy, secrets live in GitHub, local sign-in is mocked

Date: 2026-12-17 · Decision: accepted · Deciders: owner

## Context
Releases were `task infra:aws:push` plus a local `tofu apply` (ADR-0033), which needed AWS and
Cloudflare credentials and the app secrets on the owner's machine. Local testing needed the real
Google client (the mock was removed on 2026-12-12 because nothing used it) or a hand-made gateway.

## Decision
- Work happens on branches. `main` changes only through a pull request (ruleset `main`: no bypass
  actors, linear history, squash or rebase, the branch must be up to date, check `required` green).
- `ci.yaml` runs on pull requests: lint and format, generated code committed, govulncheck and
  `npm audit`, unit tests with race, Postgres integration, web, all three images for `linux/arm64`,
  `smoke` (the compose stack plus `test/smoke/smoke.sh`), infra checks, and a read-only `tofu plan`
  (role `mneme-github-plan`, same-repo pull requests only). Job `required` sums them up.
- `deploy.yaml` runs on every push to `main` (and by hand with an older tag to roll back), one at a
  time, in the GitHub environment `production` (role `mneme-github-deploy`, trusted only for that
  environment): build and push missing images tagged with the 12-char sha, copy the app secrets
  from the environment into `mneme-prod/external`, set the SSM release, `tofu plan` and `apply`,
  wait for ECS to settle on the tag, then a smoke check of the public site.
- No AWS keys anywhere: GitHub OIDC roles live in the bootstrap stack, which stays local so CI
  cannot widen its own rights. GitHub holds `CLOUDFLARE_API_TOKEN` (repository) and the app
  secrets (environment `production`).
- Logs of the public repository show only resource addresses and actions of a plan, never values.
- Locally the `oidc` compose service (mock-oauth2-server) stands in for Google at
  `http://oidc.localhost:8090/google`; the app code and the Caddyfile do not know about it.

## Consequences
- A merge is a release; migrations must work with the previous release still running (expand,
  then contract in a later release), because ECS starts the new task next to the old one.
- Infrastructure changes ride the same path; `prevent_destroy` and deletion protection on the
  database stop a plan that would delete it.
- The deploy role has `AdministratorAccess` because the stack manages IAM; the guard is the trust
  policy plus the environment's branch rule.
- A secret change takes effect with the next deploy; a run by hand restarts the task when only
  secrets changed.

## Alternatives considered
- Secrets kept only in AWS Secrets Manager — the owner wants one place in GitHub and none on disk.
- CD only swaps images, tofu by hand — keeps local credentials and a second release path.
- Fixed `X-User-ID` gateway for local tests — skips sessions and supports one person only.
- CI again on `main` after the merge — the up-to-date rule makes it the same commit tree.

## Revisit when
Someone else gets write access, a second environment appears, or the AWS account leaves the Free plan.
