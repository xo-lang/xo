#!/bin/bash
# std/deque's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop deque` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's container/list" in
# std/deque_test.xo sends generated input to internal/goref/deque, which
# answers with Go's container/list; every answer must match. std/deque is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=deque --fuzz="as Go's container/list" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's container/list ${v} through internal/goref/deque: 20,000 generated cases of the property test (operation sequences on both ends and their answers), every answer matched"
