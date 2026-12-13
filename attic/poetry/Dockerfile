# syntax=docker/dockerfile:1

FROM debian:trixie-slim AS dictionary
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /work
COPY poetry/scripts/stress.sh ./
RUN --mount=type=cache,target=/cache sh stress.sh /cache/data && mkdir -p /data && cp /cache/data/stress.txt.gz /data/

FROM golang:1.27.3-trixie AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=/src/go.work

COPY kit/go.mod kit/go.sum ./kit/
COPY contracts/go.mod contracts/go.sum ./contracts/
COPY drive/go.mod drive/go.sum ./drive/
COPY poetry/go.mod poetry/go.sum ./poetry/
RUN printf 'go 1.27.3\n\nuse (\n\t./contracts\n\t./drive\n\t./kit\n\t./poetry\n)\n\nreplace (\n\tgithub.com/aretedu/mneme-contracts v0.0.0 => ./contracts\n\tgithub.com/aretedu/mneme-drive v0.0.0 => ./drive\n\tgithub.com/aretedu/mneme-kit v0.0.0 => ./kit\n)\n' > go.work
RUN --mount=type=cache,target=/go/pkg/mod \
    cd poetry && go mod download

COPY kit ./kit
COPY contracts ./contracts
COPY drive/client ./drive/client
COPY poetry/cmd ./poetry/cmd
COPY poetry/internal ./poetry/internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd poetry && go build -trimpath -ldflags="-s -w" -o /out/mneme-poetry ./cmd/poetry

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=dictionary /data /data
COPY --from=build /out/mneme-poetry /usr/local/bin/mneme-poetry
ENV MNEME_STRESS_DICTIONARY_PATH=/data/stress.txt.gz
EXPOSE 8080 9090
ENTRYPOINT ["/usr/local/bin/mneme-poetry"]
