#!/bin/bash
# std/simd's interop evidence (decision 0769 item 1, task #1841), run by
# `go run ./scripts/stdproven interop simd` from the checkout's root with
# XO_CLI set. The real library: the Go-reference property sends generated
# float32 vectors to internal/goref/simd, which answers with gonum's
# blas32 and the IEEE product; every answer must match.
set -u
set -o pipefail
total=0
props=(
  "the bulk add, sub and mul kernels answer as gonum's blas32 and the IEEE product"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=simd --run="$p" --cases=2000 --ref --real 2>&1)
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
echo "measure: gonum's blas32 with Go ${v} through internal/goref/simd: 2,000 generated cases of each of ${total} reference properties (bulk add, sub and mul), every answer matched"
