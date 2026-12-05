# Devnet

Two ways to run the local stack.

## Local processes

The single-node network lives in `.devnet/` (git-ignored) and is managed by
`scripts/devnet.sh` / `make`.

```bash
make dev       # build + init + start (foreground)
make status
make stop
make reset
```

Ports: RPC `:26657`, REST `:1317`, gRPC `:9090`. The indexer and faucet are
separate processes:

```bash
make indexer   # Postgres in Docker + indexer on :8088
make faucet    # faucet on :8090
```

## Compose

Node, faucet, indexer and Postgres in one project:

```bash
make dev-docker
make dev-down
```

| Service | Port | Notes |
|---|---|---|
| `node` | 26657, 1317, 9090 | mabed devnet, 1s blocks, `.devnet` volume |
| `faucet` | 8090 | `mabed faucet serve`, sdk-dev key |
| `indexer` | 8088 | REST, WebSocket, webhooks |
| `postgres` | 5433 | indexer database |

State is kept in the `mabed-node` and `mabed-pg` volumes. To start over:

```bash
docker compose -f devnet/docker-compose.yml down -v
```

The node container binds RPC to `0.0.0.0` (local runs keep loopback) and enables
CORS, so the dashboard can connect to `http://127.0.0.1:26657` and the indexer
to `http://127.0.0.1:8088`.

A multi-node validator testnet remains a later-phase concern.
