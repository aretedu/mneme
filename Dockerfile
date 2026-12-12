# syntax=docker/dockerfile:1

FROM golang:1.27.3-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=/src/go.work

COPY kit/go.mod kit/go.sum ./kit/
COPY contracts/go.mod contracts/go.sum ./contracts/
COPY admin/go.mod admin/go.sum ./admin/
RUN printf 'go 1.27.3\n\nuse (\n\t./admin\n\t./contracts\n\t./kit\n)\n\nreplace (\n\tgithub.com/aretedu/mneme-contracts v0.0.0 => ./contracts\n\tgithub.com/aretedu/mneme-kit v0.0.0 => ./kit\n)\n' > go.work
RUN --mount=type=cache,target=/go/pkg/mod \
    cd admin && go mod download

COPY kit ./kit
COPY contracts ./contracts
COPY admin/cmd ./admin/cmd
COPY admin/internal ./admin/internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd admin && go build -trimpath -ldflags="-s -w" -o /out/mneme-admin ./cmd/admin

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mneme-admin /mneme-admin
USER nonroot:nonroot
EXPOSE 8080 9090
ENTRYPOINT ["/mneme-admin"]
