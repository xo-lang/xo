#!/bin/bash
# std/maphash's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop maphash` from the checkout's root with
# XO_CLI set. The real library: the property test "std/maphash agrees with
# Go's hash/maphash on equal inputs" in std/maphash_test.xo sends generated
# input to internal/goref/maphash, which answers with Go's hash/maphash;
# every answer must match. Go's hash/maphash Seed is random, so its output
# is not comparable across processes: the answers are the library's
# equal-input rules (split Write, Reset, WriteString against Write).
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=maphash --fuzz="agrees with Go's hash/maphash" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's hash/maphash ${v} through internal/goref/maphash: 20,000 generated cases of the property test (equal inputs equal hashes across split Writes, Reset and WriteString), every answer matched"
