## mneme-infra

Local stack of the mneme platform. Expects the other repos as siblings:

```
mneme/
  infra/       this repo
  kit/         shared Go code
  contracts/   gRPC contracts
  cards/       cards service
  users/       users service (accounts, sign-in, sessions)
  web/         UI
  go.work      local workspace, outside every repo
```

```
task up         # build and start everything
task down
task logs -- users gateway
task psql:cards / task psql:users
task down:volumes
```

Then `task dev` in `../web` and open http://localhost:5173.

| service | address | notes |
| --- | --- | --- |
| gateway (Caddy) | http://localhost:8000 | the only entry to the services |
| mock OIDC | http://oidc.localhost:8090 | stands in for Google: any user name, claims as JSON |
| postgres | localhost:5432 | one database and role per service (`cards`/`cards`, `users`/`users`), superuser `postgres` |
| VictoriaMetrics | http://localhost:8428/vmui | OTLP metrics from services, scrapes the gateway and the Victoria backends |
| VictoriaLogs | http://localhost:9428/select/vmui | OTLP logs |
| VictoriaTraces | http://localhost:10428 | OTLP traces from services and the gateway, read through Grafana |
| Grafana | http://localhost:3000 | anonymous admin, dashboards `mneme-cards` and `mneme-users` |

## gateway

- `/auth/google/{login,callback}`, `/auth/logout`, `/auth/status` → users, public
- `/api/users/*` → users, `/api/{cards,decks,review}*` → cards, both behind
  `forward_auth` to users' `/auth/session`: the session cookie is checked,
  writes from a foreign `Origin` are refused, and the user id is passed on as
  `X-User-ID`; a client-sent `X-User-ID` is always stripped first
- `/auth/session` itself is not routed, services publish no ports
- every request gets a gateway span, so one trace covers the session check and
  the service call; Caddy exports it over OTLP/HTTP (`OTEL_*` env)

## sign-in locally

Users is configured with the mock provider as its "Google" issuer
(`http://oidc.localhost:8090/google`). Browsers resolve `*.localhost` to the
loopback, and inside the compose network `oidc.localhost` points at the mock's
fixed address, so the browser and the users container see the same issuer URL.
The sign-in page of the mock accepts any user name; put `sub`, `email`, `name`,
`picture` into the claims field to choose who you are. The public origin is
`http://localhost:5173` (the Vite dev server proxies `/api` and `/auth` here).

For real Google set `MNEME_IDENTITY_GOOGLE_ISSUER` back to its default,
`MNEME_IDENTITY_GOOGLE_CLIENT_ID`/`_SECRET` from a Google OAuth client and
register `<public origin>/auth/google/callback` as its redirect URI.

## notes

- images of Go services are built with the parent folder as context, because
  `mneme-kit` and `mneme-contracts` are not published yet
- new database for a service: add a role and database to `postgres/init`
  (runs only on an empty volume) and migrate jobs to `compose.yaml`
