# Devnet

Single-node local network lives in `.devnet/` (git-ignored) and is managed by
`scripts/devnet.sh` / `make`.

```bash
make dev      # build + init + start (foreground)
make status
make stop
make reset
```

A multi-node compose setup for the 3–5 validator testnet will live here in a
later phase. Today the script is enough: 1s blocks, REST on `:1317`, RPC on
`:26657`.
