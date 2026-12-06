#!/bin/bash
# std/protojson's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop protojson` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/protojson_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with protobuf-go's protojson; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/protojson's well known types read and write as protobuf-go's protojson (task #1430)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=protojson --fuzz="$p" --cases=5000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'google.golang.org/protobuf v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no google.golang.org/protobuf version in internal/goref"; exit 1; }
echo "measure: protobuf-go's protojson ${v} through internal/goref: 5,000 generated cases of each of ${total} reference properties (std/protojson's well known types read and write as protobuf-go's protojson (task #1430)), every answer matched"
