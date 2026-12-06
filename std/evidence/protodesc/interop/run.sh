#!/bin/bash
# std/protodesc's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop protodesc` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/protodesc_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with protobuf-go and bufbuild/protocompile; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361)"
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
v=$(grep -hoE 'google.golang.org/protobuf v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no google.golang.org/protobuf version in internal/goref"; exit 1; }
echo "measure: protobuf-go and bufbuild/protocompile ${v} through internal/goref: 1,000 generated cases of each of ${total} reference properties (decode and encode are protobuf-go's Unmarshal and deterministic Marshal of a FileDescriptorProto (task #1361); std/protoparse's descriptors answer as bufbuild/protocompile (reference internal/goref/protoparse)), every answer matched"
