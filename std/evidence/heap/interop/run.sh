#!/bin/bash
# std/heap's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop heap` from the checkout's root with
# XO_CLI set. The real library: the property test "are Go's container/heap" in
# std/heap_test.xo sends generated input to internal/goref/heap, which
# answers with Go's container/heap; every answer must match. std/heap is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=heap --fuzz="are Go's container/heap" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's container/heap ${v} through internal/goref/heap: 20,000 generated cases of the property test (push, pop, fix and remove sequences, order and answers), every answer matched"
