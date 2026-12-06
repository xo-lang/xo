#!/bin/bash
# std/smtp's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop smtp` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/smtp_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with Go's net/smtp; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/smtp answers as net/smtp (reference internal/goref/smtp)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=smtp --fuzz="$p" --cases=2000 --ref 2>&1)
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
echo "measure: Go's net/smtp ${v} through internal/goref: 2,000 generated cases of each of ${total} reference properties (std/smtp answers as net/smtp (reference internal/goref/smtp)), every answer matched"
