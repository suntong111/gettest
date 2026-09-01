FROM golang:1.22-bookworm AS builder

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/vdm-server ./cmd/vdm

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl ffmpeg tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10005 --create-home --home-dir /app vdm
WORKDIR /app
COPY --from=builder /out/vdm-server /app/vdm-server
RUN mkdir -p /app/config /app/data/voice /app/logs \
    && chown -R vdm:vdm /app
USER vdm
EXPOSE 16662 16663
ENTRYPOINT ["/app/vdm-server"]
