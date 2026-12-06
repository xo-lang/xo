#!/bin/bash
# std/archive's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop archive` from the checkout's root with
# XO_CLI set. The real library: the property test "read archives as Go's archive/tar and archive/zip" in
# std/archive_test.xo sends generated input to internal/goref/archive, which
# answers with Go's archive/tar and archive/zip; every answer must match. std/archive is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=std/archive --fuzz="read archives as Go's archive/tar and archive/zip" --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/archive && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's archive/tar and archive/zip ${v} through internal/goref/archive: 5,000 generated cases of the property test (tar and zip archives written and mutated, then read), every answer matched"
