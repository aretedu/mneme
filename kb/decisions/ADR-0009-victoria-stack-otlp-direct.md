---
id: adr-0009-victoria-stack-otlp-direct
type: adr
title: Victoria stack with direct OTLP push
summary: Services push traces, metrics and logs via the OTel SDK over OTLP/HTTP directly to VictoriaTraces, VictoriaMetrics and VictoriaLogs; Grafana reads them; no collector.
tags: [decision, observability]
related: [observability-gotchas, kit-library]
sources: [kit/telemetry, infra/compose.yaml, infra/observability]
status: active
confidence: verified
last_verified: 2026-11-30@967e78e
decision: accepted
---
# ADR-0009: Victoria stack with direct OTLP push

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Decision
Each signal is enabled by its `MNEME_TELEMETRY_*_ENDPOINT` (empty = off). VictoriaMetrics runs with
`-opentelemetry.usePrometheusNaming`, so metrics read like `http_server_request_duration_seconds_bucket`.
Caddy exports gateway spans, so one trace covers the session check and the service call.

## Consequences
- No buffering when a backend is down; acceptable for a local, early stack.
- Dashboards exist only for cards and users; they were generated from a python template kept outside the repos.

## Revisit when
Several environments or sampling and routing rules are needed: add an OTel collector.
