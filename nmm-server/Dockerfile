FROM golang:1.22-bookworm AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/nmm-server ./cmd/nmm

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl iputils-ping tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10006 --create-home --home-dir /app nmm
WORKDIR /app
COPY --from=builder /out/nmm-server /app/nmm-server
RUN mkdir -p /app/config /app/data /app/logs && chown -R nmm:nmm /app
USER nmm
EXPOSE 16666
ENTRYPOINT ["/app/nmm-server"]
