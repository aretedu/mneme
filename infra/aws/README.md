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
| secrets | `mneme-<env>/generated` (role password, database URL, fake billing secret, tunnel token; made by OpenTofu) and `mneme-<env>/external` (filled by hand) |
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

## First time

```
cd infra/aws/bootstrap && tofu init && tofu apply   # state bucket, KMS key, writes ../backend.tfbackend
cd .. && tofu init -backend-config=backend.tfbackend
tofu apply                                          # everything; the service has 0 tasks until a release exists
task infra:aws:secrets:set                          # Google client id and secret, Jev and Anthropic keys, webhook
```

Then:

1. If the zone already has a record for the domain, delete it first: OpenTofu creates the CNAME.
2. In Google Cloud add `https://<domain>/auth/google/callback` as a redirect URI of the OAuth client
   and publish the consent screen.
3. A release (below).
4. `task infra:aws:admin:grant -- you@example.com`.

## Every release

```
task infra:aws:push   # images of HEAD (clean tree only), tag = 12-char sha, stored in SSM /mneme/<env>/image-tag
tofu apply            # deploys that tag together with any infrastructure change
```

The running tag lives in SSM, not in a variable, so `tofu apply` from any machine deploys the same
release. To roll back, set the parameter to an older tag (`aws ssm put-parameter --name
/mneme/prod/image-tag --value <sha> --overwrite`; its images are still in ECR) and `tofu apply`.
`task infra:aws:logs` follows the container logs.

## Notes

- Migrations run on every task start; `provision.sql` is idempotent and also resets the `mneme`
  role password from the generated secret.
- Containers cannot reach the instance metadata (hop limit 1); the app gets S3 credentials from
  the ECS task role through the default AWS chain (`kit/objectstore` with no keys).
- The instance's AMI is pinned after creation; `tofu apply -replace=aws_instance.host` picks the
  latest ECS-optimized image. A change of the user data replaces the instance too.
- The database and the state bucket have `prevent_destroy`; RDS also has deletion protection and a
  final snapshot.
- Billing still uses the fake provider: anyone can "buy" Plus or Pro, which raises their AI budget
  paid from the owner's model keys.
