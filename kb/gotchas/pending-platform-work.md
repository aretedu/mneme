---
id: pending-platform-work
type: gotcha
title: Continuous deploy needs a one-time setup outside the repo
summary: Deploys rely on OIDC roles, the production environment with secrets and rulesets that live outside CI; done for aretedu/mneme on 2026-12-17, to repeat for a new account or repository.
tags: [gotcha, platform, ci, production, github]
related: [adr-0036-ci-cd-and-local-sign-in, adr-0033-aws-ecs-on-ec2-with-rds, infra-stack, stress-dictionary-license]
sources: [infra/aws/README.md, infra/aws/bootstrap/github.tf, .github/workflows/deploy.yaml, .github/workflows/ci.yaml, infra/github/rulesets/main.json, infra/github/repos.json]
status: active
confidence: verified
last_verified: 2026-12-17@fb49fdd
---
**Symptom:** `plan` or `deploy` fails at `configure-aws-credentials` ("Not authorized to perform
sts:AssumeRoleWithWebIdentity"), at the secrets step ("secret ... is empty"), or pushes to `main`
still work.

**Cause:** the GitHub side and the IAM roles are not code that CI may apply itself
([ADR-0036](../decisions/ADR-0036-ci-cd-and-local-sign-in.md)): the roles live in the local-state
bootstrap stack, environments and secrets are set in GitHub, rulesets need `gh` with admin rights.
All of it is in place since 2026-12-17; the symptom returns with a new AWS account, a recreated
repository or a deleted secret.

A second cause of the same AssumeRole error: GitHub signs tokens of this repository with the
immutable subject `repo:<owner>@<id>/<name>@<id>:...`, so a trust policy on `repo:aretedu/mneme:...`
never matches (`infra/aws/bootstrap/github.tf`, fixed on 2026-12-17).

**Fix:** the steps under "Continuous deploy, once" in `infra/aws/README.md`. Still open from earlier:
Postgres backups beyond the Free plan's one day, the stress dictionary license (poetry is shelved).

**Detect earlier:** a pull request whose `plan` job is red on the first step.
