#!/bin/bash
# std/grpcreflect's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop grpcreflect` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/grpcreflect_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with grpc-go's reflection server and protobuf-go; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "generated descriptors answer as grpc-go's reflection server (task #1449)"
  "hostile reflection messages decode as protobuf-go's (task #1519)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=grpcreflect --fuzz="$p" --cases=2000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'google.golang.org/grpc v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no google.golang.org/grpc version in internal/goref"; exit 1; }
echo "measure: grpc-go's reflection server and protobuf-go ${v} through internal/goref: 2,000 generated cases of each of ${total} reference properties (generated descriptors answer as grpc-go's reflection server (task #1449); hostile reflection messages decode as protobuf-go's (task #1519)), every answer matched"
