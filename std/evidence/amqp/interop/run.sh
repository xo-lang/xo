#!/bin/bash
# std/amqp's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop amqp` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/amqp_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with github.com/Azure/go-amqp; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=amqp --fuzz="$p" --cases=5000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'github.com/Azure/go-amqp v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/Azure/go-amqp version in internal/goref"; exit 1; }
echo "measure: github.com/Azure/go-amqp ${v} through internal/goref: 5,000 generated cases of each of ${total} reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched"
