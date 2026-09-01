FROM golang:1.25-bookworm AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/webmims-api ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10001 --create-home --home-dir /app webmims
WORKDIR /app
COPY --from=builder /out/webmims-api /app/webmims-api
RUN mkdir -p /app/data/screen-config /app/data/photos/cap /app/data/photos/screen \
    && chown -R webmims:webmims /app
USER webmims
EXPOSE 8092
ENTRYPOINT ["/app/webmims-api"]
