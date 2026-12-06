#!/bin/bash
# std/cli's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop cli` from the checkout's root with
# XO_CLI set. The real library: the property test "parses as Go's flag" in
# std/cli_test.xo sends generated input to internal/goref/cli, which
# answers with Go's flag; every answer must match. std/cli is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=cli --fuzz="parses as Go's flag" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's flag ${v} through internal/goref/cli: 20,000 generated cases of the property test (argument lists parsed with single-dash long flags and stop at the first positional), every answer matched"
