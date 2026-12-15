# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:24.22.0-alpine AS build
WORKDIR /web
COPY --from=web package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY --from=web index.html tsconfig.json vite.config.ts ./
COPY --from=web public ./public
COPY --from=web src ./src
RUN npm run build

FROM caddy:2.11.6-alpine
COPY --from=build /web/dist /srv/web
COPY Caddyfile /etc/caddy/Caddyfile
