## mneme-infra

Local stack of the mneme platform. Expects the other repos as siblings:

```
mneme/
  infra/      this repo
  kit/        shared Go code
  cards/      cards service
  web/        UI
  go.work     local workspace, outside every repo
```

```
task up         # build and start everything
task down
task logs -- cards gateway
task psql:cards
task down:volumes
```

| service | address | notes |
| --- | --- | --- |
| gateway (Caddy) | http://localhost:8000 | the only entry to the services; `/api/{cards,decks,review}` → cards |
| postgres | localhost:5432 | one database and role per service (`cards`/`cards`), superuser `postgres` |
| VictoriaMetrics | http://localhost:8428/vmui | OTLP metrics from services, scrapes the gateway and the Victoria backends |
| VictoriaLogs | http://localhost:9428/select/vmui | OTLP logs |
| VictoriaTraces | http://localhost:10428 | OTLP traces, read through Grafana |
| Grafana | http://localhost:3000 | anonymous admin, dashboard `mneme-cards` |

Services publish no ports; everything goes through the gateway. The UI dev
server (`task dev` in `../web`) proxies `/api` to the gateway.

Until there is sign-in the gateway passes the client's `X-User-ID` through, so
the stack is for local use only. Images of Go services are built with the
parent folder as context, because `mneme-kit` is not published yet.

New database for a service: add a role and database to `postgres/init`
(runs only on an empty volume) and a migrate job to `compose.yaml`.
