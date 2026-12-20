#!/bin/sh
# Cross-backend differential fuzzer across native (arm64/amd64), llvm, and wasm (task #2533).
#
# Usage:
#   ./scripts/diff-fuzz.sh [--seeds=50] [--first=1] [--keep=DIR] [--passes=FLAGS]
#   ./scripts/diff-fuzz.sh --fuzztime=5m
set -eu

SEEDS=50
FIRST=1
KEEP=""
PASSES=""
FUZZTIME=""

for arg in "$@"; do
  case "$arg" in
    --seeds=*) SEEDS="${arg#--seeds=}" ;;
    --first=*) FIRST="${arg#--first=}" ;;
    --keep=*) KEEP="${arg#--keep=}" ;;
    --passes=*) PASSES="${arg#--passes=}" ;;
    --fuzztime=*) FUZZTIME="${arg#--fuzztime=}" ;;
    -h|--help)
      sed -n '2,6p' "$0"
      exit 0
      ;;
    *)
      echo "diff-fuzz.sh: unknown option: $arg" >&2
      exit 2
      ;;
  esac
done

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

if [ -n "$PASSES" ]; then
  export XO_DIFF3_PASSES="$PASSES"
fi
if [ -n "$KEEP" ]; then
  export XO_DIFF3_KEEP="$KEEP"
fi

if [ -n "$FUZZTIME" ]; then
  echo "diff-fuzz: running FuzzCrossBackendDiff for ${FUZZTIME} across native/llvm/wasm..."
  exec go test -v -run='^$' -fuzz='^FuzzCrossBackendDiff$' -fuzztime="$FUZZTIME" ./internal/progen
else
  export XO_DIFF3_SEEDS="$SEEDS"
  export XO_DIFF3_FIRST="$FIRST"
  echo "diff-fuzz: running ${SEEDS} seeds starting at ${FIRST} across native/llvm/wasm..."
  exec go test -v -count=1 -run='^TestCrossBackendDiff$' ./internal/progen
fi
