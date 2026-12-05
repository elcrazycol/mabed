# Devnet node image. Build once, then compose mounts a persistent /app/.devnet.
FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY chain/go.mod chain/go.sum ./
RUN go mod download
COPY chain/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/mabed ./cmd/mabed

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates jq perl curl procps \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/mabed /usr/local/bin/mabed
COPY scripts/devnet.sh /app/scripts/devnet.sh
RUN chmod +x /app/scripts/devnet.sh
WORKDIR /app
ENV BIN=/usr/local/bin/mabed \
    MABED_HOME=/app/.devnet/node0
EXPOSE 26657 1317 9090
CMD ["sh", "-c", "./scripts/devnet.sh init && exec ./scripts/devnet.sh start"]
