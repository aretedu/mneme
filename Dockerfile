# syntax=docker/dockerfile:1

FROM golang:1.27.3-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=/src/go.work

COPY kit/go.mod kit/go.sum ./kit/
COPY contracts/go.mod contracts/go.sum ./contracts/
COPY drive/go.mod drive/go.sum ./drive/
COPY cards/go.mod cards/go.sum ./cards/
RUN printf 'go 1.27.3\n\nuse (\n\t./cards\n\t./contracts\n\t./drive\n\t./kit\n)\n\nreplace (\n\tgithub.com/aretedu/mneme-contracts v0.0.0 => ./contracts\n\tgithub.com/aretedu/mneme-drive v0.0.0 => ./drive\n\tgithub.com/aretedu/mneme-kit v0.0.0 => ./kit\n)\n' > go.work
RUN --mount=type=cache,target=/go/pkg/mod \
    cd cards && go mod download

COPY kit ./kit
COPY contracts ./contracts
COPY drive/client ./drive/client
COPY cards/cmd ./cards/cmd
COPY cards/internal ./cards/internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd cards && go build -trimpath -ldflags="-s -w" -o /out/mneme-cards ./cmd/cards

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mneme-cards /mneme-cards
USER nonroot:nonroot
EXPOSE 8080 9090
ENTRYPOINT ["/mneme-cards"]
