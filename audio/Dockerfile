# syntax=docker/dockerfile:1

FROM debian:trixie-slim AS models
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl bzip2 jq \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /work
COPY audio/internal/speech/catalog/voices.json audio/scripts/models.sh ./
RUN --mount=type=cache,target=/cache sh models.sh /cache/models voices.json && cp -r /cache/models /models

FROM golang:1.27.3-trixie AS build
WORKDIR /src
ENV CGO_ENABLED=1 GOWORK=/src/go.work

COPY kit/go.mod kit/go.sum ./kit/
COPY contracts/go.mod contracts/go.sum ./contracts/
COPY drive/go.mod drive/go.sum ./drive/
COPY audio/go.mod audio/go.sum ./audio/
RUN printf 'go 1.27.3\n\nuse (\n\t./audio\n\t./contracts\n\t./drive\n\t./kit\n)\n\nreplace (\n\tgithub.com/aretedu/mneme-contracts v0.0.0 => ./contracts\n\tgithub.com/aretedu/mneme-drive v0.0.0 => ./drive\n\tgithub.com/aretedu/mneme-kit v0.0.0 => ./kit\n)\n' > go.work
RUN --mount=type=cache,target=/go/pkg/mod \
    cd audio && go mod download

COPY kit ./kit
COPY contracts ./contracts
COPY drive/client ./drive/client
COPY audio/cmd ./audio/cmd
COPY audio/internal ./audio/internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd audio && go build -trimpath -ldflags="-s -w" -o /out/mneme-audio ./cmd/audio \
 && mkdir -p /out/lib \
 && cp "$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-linux/v2)/lib/x86_64-unknown-linux-gnu/"*.so /out/lib/

FROM debian:trixie-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ffmpeg espeak-ng \
 && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/lib/ /usr/local/lib/
RUN ldconfig
COPY --from=models /models /models
COPY --from=build /out/mneme-audio /usr/local/bin/mneme-audio
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/usr/local/bin/mneme-audio"]
