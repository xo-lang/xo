#!/bin/bash
# std/path's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop path` from the checkout's root with
# XO_CLI set. The real library: the property test "answers as Go's path (reference" in
# std/path_test.xo sends generated input to internal/goref/path, which
# answers with Go's path; every answer must match. std/path is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=path --fuzz="answers as Go's path (reference" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/path && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's path ${v} through internal/goref/path: 20,000 generated cases of the property test (Clean, Join, Split, Base, Dir, Ext, IsAbs and Match of drawn paths), every answer matched"
