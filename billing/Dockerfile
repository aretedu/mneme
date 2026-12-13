# syntax=docker/dockerfile:1

FROM golang:1.27.3-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=/src/go.work

COPY kit/go.mod kit/go.sum ./kit/
COPY contracts/go.mod contracts/go.sum ./contracts/
COPY billing/go.mod billing/go.sum ./billing/
RUN printf 'go 1.27.3\n\nuse (\n\t./billing\n\t./contracts\n\t./kit\n)\n\nreplace (\n\tgithub.com/aretedu/mneme-contracts v0.0.0 => ./contracts\n\tgithub.com/aretedu/mneme-kit v0.0.0 => ./kit\n)\n' > go.work
RUN --mount=type=cache,target=/go/pkg/mod \
    cd billing && go mod download

COPY kit ./kit
COPY contracts ./contracts
COPY billing/cmd ./billing/cmd
COPY billing/internal ./billing/internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd billing && go build -trimpath -ldflags="-s -w" -o /out/mneme-billing ./cmd/billing

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mneme-billing /mneme-billing
USER nonroot:nonroot
EXPOSE 8080 9090
ENTRYPOINT ["/mneme-billing"]
