---
id: pending-platform-work
type: gotcha
title: Continuous deploy needs a one-time setup outside the repo
summary: deploy.yaml fails until the bootstrap stack with the GitHub OIDC roles is applied, the production environment with its secrets exists on GitHub and the main ruleset is applied.
tags: [gotcha, platform, ci, production, github]
related: [adr-0036-ci-cd-and-local-sign-in, adr-0033-aws-ecs-on-ec2-with-rds, infra-stack, stress-dictionary-license]
sources: [infra/aws/README.md, infra/aws/bootstrap/github.tf, .github/workflows/deploy.yaml, .github/workflows/ci.yaml, infra/github/rulesets/main.json, infra/github/repos.json]
status: active
confidence: inferred
last_verified: 2026-12-17@5725a15
---
**Symptom:** `plan` or `deploy` fails at `configure-aws-credentials` ("Not authorized to perform
sts:AssumeRoleWithWebIdentity"), at the secrets step ("secret ... is empty"), or pushes to `main`
still work.

**Cause:** the GitHub side and the IAM roles are not code that CI may apply itself
([ADR-0036](../decisions/ADR-0036-ci-cd-and-local-sign-in.md)): the roles live in the local-state
bootstrap stack, environments and secrets are set in GitHub, rulesets need `gh` with admin rights.

A second cause of the same AssumeRole error: GitHub signs tokens of this repository with the
immutable subject `repo:<owner>@<id>/<name>@<id>:...`, so a trust policy on `repo:aretedu/mneme:...`
never matches (`infra/aws/bootstrap/github.tf`, fixed on 2026-12-17).

**Fix:** the steps under "Continuous deploy, once" in `infra/aws/README.md`. Still open from earlier:
Postgres backups beyond the Free plan's one day, the stress dictionary license (poetry is shelved).

**Detect earlier:** a pull request whose `plan` job is red on the first step.
