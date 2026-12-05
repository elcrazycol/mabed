#!/usr/bin/env bash
# Regenerates TypeScript types for the mabed modules.
set -euo pipefail

SDK_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$SDK_ROOT/sdk-ts"

SDK="$(cd "$SDK_ROOT/chain" && go list -m -f '{{.Dir}}' github.com/cosmos/cosmos-sdk)"
GOGO="$(cd "$SDK_ROOT/chain" && go list -m -f '{{.Dir}}' github.com/cosmos/gogoproto)"
CPROTO="$(cd "$SDK_ROOT/chain" && go list -m -f '{{.Dir}}' github.com/cosmos/cosmos-proto)"

rm -rf src/gen
mkdir -p src/gen

protoc \
  -I "$SDK_ROOT/proto" -I "$SDK/proto" -I "$GOGO" -I "$CPROTO/proto" \
  --plugin=protoc-gen-ts_proto=./node_modules/.bin/protoc-gen-ts_proto \
  --ts_proto_out=./src/gen \
  --ts_proto_opt=esModuleInterop=true,outputServices=default,outputClientImpl=true,useOptionals=messages,useProtobufjs=true,enumsAsLiterals=true \
  "$SDK_ROOT/proto/mabed/accounts/v1/accounts.proto" \
  "$SDK_ROOT/proto/mabed/payments/v1/payments.proto" \
  "$SDK_ROOT/proto/mabed/tokenfactory/v1/tokenfactory.proto" \
  "$SDK_ROOT/proto/mabed/nftfactory/v1/nftfactory.proto" \
  "$SDK_ROOT/proto/mabed/apps/v1/apps.proto" \
  "$SDK_ROOT/proto/mabed/fees/v1/fees.proto" \
  "$SDK_ROOT/proto/mabed/names/v1/names.proto" \
  "$SDK/proto/cosmos/base/v1beta1/coin.proto"

echo "generated into sdk-ts/src/gen"
