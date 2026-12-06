#!/bin/bash
# std/migrate's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop migrate` from the checkout's root with
# XO_CLI set. The real library: the property test "agrees with goose's sqlparser" in
# std/migrate_test.xo sends generated input to internal/goref/migrate, which
# answers with pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go; every answer must match. std/migrate is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=migrate --fuzz="agrees with goose's sqlparser" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/migrate && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: pressly/goose v3.27.3's sqlparser (copied into internal/goref/migrate), Go ${v} through internal/goref/migrate: 20,000 generated cases of the property test (generated migration files: Up, Down, transaction mode or the error), every answer matched"
