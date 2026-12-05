#!/usr/bin/env bash
# Runs the indexer against a local Postgres in Docker and the local devnet.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONTAINER="${MABED_INDEXER_PG:-mabed-indexer-pg}"

if ! docker inspect "$CONTAINER" >/dev/null 2>&1; then
  echo "[indexer] starting postgres $CONTAINER on :5433"
  docker run -d --name "$CONTAINER" \
    -e POSTGRES_USER=mabed \
    -e POSTGRES_PASSWORD=mabed \
    -e POSTGRES_DB=mabed \
    -p 5433:5432 \
    postgres:16 >/dev/null
else
  docker start "$CONTAINER" >/dev/null 2>&1 || true
fi

for _ in $(seq 1 30); do
  if docker exec "$CONTAINER" pg_isready -U mabed -d mabed >/dev/null 2>&1; then
    break
  fi
  sleep 0.5
done

cd "$ROOT/indexer"
go build -o build/mabed-indexer ./cmd/mabed-indexer
exec ./build/mabed-indexer
