#!/bin/bash
# std/fnv's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop fnv` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's hash/fnv" in
# std/fnv_test.xo sends generated input to internal/goref/fnv, which
# answers with Go's hash/fnv; every answer must match. std/fnv is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=fnv --fuzz="as Go's hash/fnv" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's hash/fnv ${v} through internal/goref/fnv: 20,000 generated cases of the property test (FNV-1 and FNV-1a sums at every width and incremental updates), every answer matched"
