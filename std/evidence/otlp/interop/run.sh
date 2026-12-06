#!/bin/bash
# std/otlp's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop otlp` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/otlp_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with protobuf-go over the OpenTelemetry protos; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/otlp encodes generated traces as protobuf-go marshals them (task #1448)"
  "std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=std/otlp --fuzz="$p" --cases=2000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'go.opentelemetry.io/proto/otlp v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no go.opentelemetry.io/proto/otlp version in internal/goref"; exit 1; }
echo "measure: protobuf-go over the OpenTelemetry protos ${v} through internal/goref: 2,000 generated cases of each of ${total} reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched"
