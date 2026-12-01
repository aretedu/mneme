# syntax=docker/dockerfile:1

FROM golang:1.27.3-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=/src/go.work

COPY kit/go.mod kit/go.sum ./kit/
COPY contracts/go.mod contracts/go.sum ./contracts/
COPY ai/go.mod ai/go.sum ./ai/
COPY assistant/go.mod assistant/go.sum ./assistant/
RUN printf 'go 1.27.3\n\nuse (\n\t./ai\n\t./assistant\n\t./contracts\n\t./kit\n)\n\nreplace (\n\tgithub.com/aretedu/mneme-ai v0.0.0 => ./ai\n\tgithub.com/aretedu/mneme-contracts v0.0.0 => ./contracts\n\tgithub.com/aretedu/mneme-kit v0.0.0 => ./kit\n)\n' > go.work
RUN --mount=type=cache,target=/go/pkg/mod \
    cd assistant && go mod download

COPY kit ./kit
COPY contracts ./contracts
COPY ai ./ai
COPY assistant/cmd ./assistant/cmd
COPY assistant/internal ./assistant/internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd assistant && go build -trimpath -ldflags="-s -w" -o /out/mneme-assistant ./cmd/assistant

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mneme-assistant /mneme-assistant
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/mneme-assistant"]
