# infra/aws

Production on AWS, written for OpenTofu (`tofu` ≥ 1.10; the state encryption block is
OpenTofu-only, so plain Terraform will not read this stack). OpenTofu runs in this folder; the
helper tasks run from the repo root with the `infra:aws:` prefix.

## Shape

| piece | what |
| --- | --- |
| VPC | two public subnets (the host) and two private ones (RDS), no NAT; S3 gateway endpoint; the host has no inbound rules at all |
| ECS on EC2 | one ECS-optimized AL2023 instance (`t4g.small` by default) with a public IPv4 for outbound traffic, one service with one task, bridge network |
| task | `provision` (psql, creates role `mneme`, database and schemas as the RDS master) → `migrate` (every module) → `mneme` → `gateway` (Caddy on `:80`, no published ports, client IP from `CF-Connecting-IP`) → `cloudflared` (outbound tunnel to Cloudflare) |
| RDS | PostgreSQL 18, `db.t4g.micro`, private, TLS forced, encrypted, 1 day of point-in-time backups (the Free plan maximum; `db_backup_retention_days`), deletion protection; the master password is managed by RDS in Secrets Manager |
| S3 | bucket `mneme-<env>-drive-<account>` for the library through the task role; versioned, old versions erased after 7 days |
| ECR | `mneme-<env>/app`, `/gateway`, `/migrate`, immutable tags (the git sha), scan on push, last 30 kept |
| secrets | `mneme-<env>/generated` (role password, database URL, fake billing secret, tunnel token; made by OpenTofu) and `mneme-<env>/external` (copied from GitHub by every deploy) |
| Cloudflare | tunnel `mneme-<env>` with its ingress rule (`<domain>` → `http://gateway:80`) and the proxied CNAME to it; the tunnel token goes into the `generated` secret |
| logs | CloudWatch group `/mneme/<env>`, 30 days, one stream per container; OTel telemetry is off (no endpoints) |

Rough cost in eu-central-1: about $40 a month (instance ~$14, RDS with storage ~$16, public IPv4 ~$3.7,
root volume ~$3, Secrets Manager and KMS ~$2, logs and the rest ~$1). On the AWS Free plan it comes out of
the credits; `t4g.small` and `db.t4g.micro` are allowed there.

Traffic: browser → Cloudflare (TLS) → tunnel → `cloudflared` → Caddy → `mneme`. Nothing on the host
listens to the internet; shell access is Session Manager. Deploys are rolling: the new task starts
next to the old one (no host ports to clash), `cloudflared` joins the tunnel only after the gateway
is healthy, then the old task stops. The deployment circuit breaker rolls back a task that does not
get healthy.

`tofu plan` and `tofu apply` need `CLOUDFLARE_API_TOKEN` in the environment: a token with
Account · Cloudflare Tunnel · Edit, Zone · Zone · Read and Zone · DNS · Edit on the zone
(`cloudflare_zone`).

## Releases

A merge into `main` is a release unless every changed file is under `paths-ignore` of `deploy.yaml`
(docs, kb, attic, tests, the local stack, CI and rulesets). The list names what never reaches
production, so a forgotten new folder costs an extra deploy, not a missed one. Never ignore `*.md`
as a whole: `internal/assistant/skill/files/SKILL.md` is built into the app. A skipped merge goes out
with the next deploy. For a release, `.github/workflows/deploy.yaml` builds the `app`, `gateway`
and `migrate` images of the merge commit for `platform` (tag = 12-char sha, skipped when ECR already
has it), copies the app secrets from the GitHub environment `production` into
`mneme-<env>/external`, writes the tag into SSM `/mneme/<env>/image-tag`, runs `tofu plan` and
`tofu apply` (any infrastructure change of the merge goes out with it), waits for ECS to settle on
the tag and checks the public site. Pull requests get a read-only `tofu plan` in the `ci` workflow.
The logs show only the addresses and actions of a plan: the repository is public.

Roll back: run the `deploy` workflow by hand with the older tag (its images must still be in ECR,
the last 30 are kept); it applies the current `main` configuration with that image.
`task infra:aws:logs` follows the container logs.

Nothing here runs `tofu apply` from a laptop any more, except the bootstrap stack below.

## Continuous deploy, once

1. Bootstrap stack (local state, needs admin AWS credentials once): state bucket, KMS key and the
   GitHub OIDC roles `mneme-github-deploy` (trusted for the environment `production` of
   `aretedu/mneme` only, `AdministratorAccess`) and `mneme-github-plan` (pull requests, read-only).
   The trust uses the immutable subject with the owner and repository ids (`github_subject_prefix`,
   from `gh api repos/aretedu/mneme/actions/oidc/customization/sub`); a recreated repository needs a new one.
   If the account already has the GitHub OIDC provider, import it first
   (`tofu import aws_iam_openid_connect_provider.github arn:aws:iam::<account>:oidc-provider/token.actions.githubusercontent.com`).

   ```
   cd infra/aws/bootstrap && tofu init && tofu apply
   ```

2. GitHub, repository settings:
   - Environments → `production`: deployment branches "Selected branches" → `main`; environment
     secrets `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `JEV_API_KEY`, `ANTHROPIC_API_KEY`
     (required, a deploy stops when one is empty) and `CONCIERGE_WEBHOOK_URL` (optional).
   - Secrets and variables → Actions → repository secret `CLOUDFLARE_API_TOKEN` (the plan job needs
     it too, so it is not an environment secret).
   - Actions → General: "Fork pull request workflows" requires approval for outside contributors.
3. `task infra:github:rulesets` (needs `gh` with admin rights): `main` only through pull requests
   with the check `required`, branch up to date, no bypass.

A new AWS account also needs, before the first merge: `cd infra/aws && tofu init
-backend-config=backend.tfbackend && tofu apply` once by hand, the Cloudflare zone without an old
record for the domain, `https://<domain>/auth/google/callback` as a redirect URI of the Google
client with a published consent screen, and after the first release
`task infra:aws:admin:grant -- you@example.com`.

## Notes

- Migrations run on every task start; `provision.sql` is idempotent and also resets the `mneme`
  role password from the generated secret.
- Containers cannot reach the instance metadata (hop limit 1); the app gets S3 credentials from
  the ECS task role through the default AWS chain (`kit/objectstore` with no keys).
- The instance's AMI is pinned after creation; `tofu apply -replace=aws_instance.host` picks the
  latest ECS-optimized image. A change of the user data replaces the instance too.
- The database and the state bucket have `prevent_destroy`; RDS also has deletion protection and a
  final snapshot.
- Paid plans are not on sale (`MNEME_SUBSCRIPTIONS_PROVIDER=none`) until a real payment provider
  exists: the fake one would let anyone take Pro and its AI budget for free. Images from before
  2026-12-17 do not know `none` and refuse to start, so a rollback to them needs the provider changed
  back first.
- All people together may spend `ai_total_daily_micros` ($5) of model cost per UTC day. It is a soft
  limit; keep a monthly spend limit in the model provider consoles as the hard one.
