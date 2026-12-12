#!/bin/bash
# std/netip's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop netip` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/testing_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with Go's net/netip and net; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/netip parses and answers as Go's net/netip and net"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=std/testing --fuzz="$p" --cases=20000 --ref 2>&1)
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
echo "measure: Go's net/netip and net ${v} through internal/goref: 20,000 generated cases of each of ${total} reference properties (std/netip parses and answers as Go's net/netip and net), every answer matched"
