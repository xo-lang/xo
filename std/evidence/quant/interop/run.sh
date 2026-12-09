#!/bin/bash
# std/quant's interop evidence (decision 0769 item 1, task #1841), run by
# `go run ./scripts/stdproven interop quant` from the checkout's root with
# XO_CLI set. The real library: the Go-reference property sends generated
# FP8 bytes to internal/goref/quant, which answers from Python's ml_dtypes
# tables; every answer must match.
set -u
set -o pipefail
total=0
props=(
  "quant's float8 decode matches ml_dtypes"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=quant --run="$p" --cases=2000 --ref --real 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Python's ml_dtypes 0.5.4 tables through internal/goref/quant with Go ${v}: 2,000 generated cases of each of ${total} reference properties (float8 decode), every answer matched"
