FROM golang:1.25-bookworm AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/vms-server ./cmd/vms

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10004 --create-home --home-dir /app vms
WORKDIR /app
COPY --from=builder /out/vms-server /app/vms-server
RUN mkdir -p /app/config /app/logs && chown -R vms:vms /app
USER vms
EXPOSE 6633
ENTRYPOINT ["/app/vms-server"]
