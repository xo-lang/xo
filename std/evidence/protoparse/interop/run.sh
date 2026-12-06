#!/bin/bash
# std/protoparse's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop protoparse` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/protodesc_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with github.com/bufbuild/protocompile; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=protodesc --fuzz="$p" --cases=1000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'github.com/bufbuild/protocompile v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/bufbuild/protocompile version in internal/goref"; exit 1; }
echo "measure: github.com/bufbuild/protocompile ${v} through internal/goref: 1,000 generated cases of each of ${total} reference properties (std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched"
