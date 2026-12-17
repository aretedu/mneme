<h1 align="center">mneme</h1>

<p align="center">
  Flash cards with spaced repetition and an AI assistant that edits your decks.
</p>

<p align="center">
  <a href="https://mneme.handziur.com"><b>▶ Live at mneme.handziur.com</b></a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black" alt="React">
  <img src="https://img.shields.io/badge/PostgreSQL-18-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL">
  <img src="https://img.shields.io/badge/AWS-ECS%20%C2%B7%20RDS%20%C2%B7%20S3-FF9900?logo=amazonwebservices&logoColor=white" alt="AWS">
  <img src="https://img.shields.io/badge/OpenTelemetry-traces%20%C2%B7%20metrics%20%C2%B7%20logs-425CC7?logo=opentelemetry&logoColor=white" alt="OpenTelemetry">
</p>

---

## What it does

- **Spaced repetition** with FSRS-5, SM-2 or Leitner, chosen per deck
- **Rich cards**: math, code and cloze blocks, photos, nested folders
- **Public registry**: share decks by link or publish them for others to copy
- **AI assistant** in chat, plus an **MCP server** so Claude, ChatGPT or Cursor can edit decks over OAuth 2.1
- **Plans and quotas**: Free, Plus and Pro with a daily AI budget and storage limits
- **Admin console** with an audited journal of every action

## How it is built

| | |
| --- | --- |
| Backend | Go modular monolith, hexagonal modules that never import each other |
| Frontend | React 19, TypeScript, Vite |
| Data | PostgreSQL 18 with a schema per bounded context, S3 for files |
| Auth | Google OIDC, server-side sessions, Caddy forward auth at the gateway |
| AI | Claude Haiku for deck work, a prompt-injection classifier in front of every model call |
| Observability | OpenTelemetry to VictoriaMetrics, VictoriaLogs, VictoriaTraces and Grafana |
| Cloud | AWS ECS on EC2, RDS, S3, Secrets Manager behind a Cloudflare tunnel, all in OpenTofu |
| Quality | golangci-lint, govulncheck, unit, Postgres and end-to-end smoke tests on every pull request |
| Delivery | every merge to main that changes the product deploys through GitHub Actions with OIDC into AWS, no stored cloud keys |

Design notes live in [`kb/`](kb/INDEX.md): domain model, 36 architecture decision records, invariants.

## Run locally

Start the stack and open http://localhost; sign-in goes to a local mock of Google, no client needed.

```bash
task infra:up
```

Commands, layout and configuration: [DEVELOPMENT.md](DEVELOPMENT.md).
