# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM alpine:3.22 AS migrations
COPY --from=src internal /src/internal
COPY --from=src kit /src/kit
RUN find /src -type f ! -path '*/migrations/*' -delete && find /src -depth -type d -empty -delete

FROM migrate/migrate:v4.18.3 AS migrate

FROM postgres:18-alpine
COPY --from=migrate /usr/local/bin/migrate /usr/local/bin/migrate
COPY --from=migrations /src /src
COPY migrate.sh provision.sql /
USER postgres
ENTRYPOINT ["sh", "/migrate.sh"]
