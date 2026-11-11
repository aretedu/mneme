# syntax=docker/dockerfile:1

FROM golang:1.27.3-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=/src/go.work

COPY kit/go.mod kit/go.sum ./kit/
COPY contracts/go.mod contracts/go.sum ./contracts/
COPY users/go.mod users/go.sum ./users/
RUN printf 'go 1.27.3\n\nuse (\n\t./users\n\t./contracts\n\t./kit\n)\n\nreplace (\n\tgithub.com/aretedu/mneme-contracts v0.0.0 => ./contracts\n\tgithub.com/aretedu/mneme-kit v0.0.0 => ./kit\n)\n' > go.work
RUN --mount=type=cache,target=/go/pkg/mod \
    cd users && go mod download

COPY kit ./kit
COPY contracts ./contracts
COPY users/cmd ./users/cmd
COPY users/internal ./users/internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd users && go build -trimpath -ldflags="-s -w" -o /out/mneme-users ./cmd/users

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mneme-users /mneme-users
USER nonroot:nonroot
EXPOSE 8080 9090
ENTRYPOINT ["/mneme-users"]
