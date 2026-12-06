#!/bin/bash
# std/csv's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop csv` from the checkout's root with
# XO_CLI set. The real library: the property test "parses and formats as Go's encoding/csv" in
# std/csv_test.xo sends generated input to internal/goref/csv, which
# answers with Go's encoding/csv; every answer must match. std/csv is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=csv --fuzz="parses and formats as Go's encoding/csv" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/csv && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's encoding/csv ${v} through internal/goref/csv: 20,000 generated cases of the property test (records parsed and formatted under drawn options, malformed input), every answer matched"
