#!/usr/bin/env bash
# Regenerates Go code for the mabed protobuf definitions.
#
# Requires protoc and protoc-gen-gocosmos:
#   go install github.com/cosmos/gogoproto/protoc-gen-gocosmos@v1.7.2
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT/chain"

SDK="$(go list -m -f '{{.Dir}}' github.com/cosmos/cosmos-sdk)"
GOGO="$(go list -m -f '{{.Dir}}' github.com/cosmos/gogoproto)"
CPROTO="$(go list -m -f '{{.Dir}}' github.com/cosmos/cosmos-proto)"
PLUGIN="$(go env GOPATH)/bin/protoc-gen-gocosmos"

[ -x "$PLUGIN" ] || {
  echo "protoc-gen-gocosmos is missing; run:" >&2
  echo "  go install github.com/cosmos/gogoproto/protoc-gen-gocosmos@v1.7.2" >&2
  exit 1
}

OUT="$ROOT/.tmp/protogen"
rm -rf "$OUT"
mkdir -p "$OUT"

cd "$ROOT"
while IFS= read -r file; do
  echo "gen $file"
  PATH="$(go env GOPATH)/bin:$PATH" protoc \
    -I proto -I "$SDK/proto" -I "$GOGO" -I "$CPROTO/proto" \
    --gocosmos_out=plugins=grpc,Mgoogle/protobuf/any.proto=github.com/cosmos/gogoproto/types/any:"$OUT" \
    "$file"
done < <(find proto/mabed -name '*.proto' | sort)

mkdir -p chain/x
cp -r "$OUT/github.com/mabed/mabed/x/"* chain/x/
echo "generated into chain/x"
