#!/usr/bin/env bash
# Run govulncheck for one Go module and fail on every advisory except the
# known-unfixable openpgp one.
#
# golang.org/x/crypto/openpgp is pulled in by the Cosmos SDK crypto package for
# key armor. The package is marked unmaintained and has no fixed version, so the
# advisory cannot be resolved here. Drop this exception when the SDK stops
# importing it.
set -euo pipefail

DIR="${1:-}"
[ -n "$DIR" ] || { echo "usage: $0 <module-dir>" >&2; exit 2; }
cd "$DIR"

KNOWN="GO-2026-5932"
STATUS=0
OUTPUT="$(govulncheck ./... 2>&1)" || STATUS=$?
IDS="$(printf '%s\n' "$OUTPUT" | grep -oE 'GO-[0-9]{4}-[0-9]+' | sort -u || true)"

if [ -z "$IDS" ]; then
  if [ "$STATUS" -ne 0 ]; then
    printf '%s\n' "$OUTPUT"
    echo "govulncheck failed without a vulnerability id" >&2
    exit 1
  fi
  echo "govulncheck: clean"
  exit 0
fi

UNEXPECTED="$(printf '%s\n' "$IDS" | grep -vx "$KNOWN" || true)"
if [ -n "$UNEXPECTED" ]; then
  printf '%s\n' "$OUTPUT"
  printf 'unexpected vulnerabilities:\n%s\n' "$UNEXPECTED" >&2
  exit 1
fi

printf 'govulncheck: only the known openpgp advisory remains (%s)\n' "$KNOWN"
