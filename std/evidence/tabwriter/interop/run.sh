#!/bin/bash
# std/tabwriter's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop tabwriter` from the checkout's root with
# XO_CLI set. The real library: the property test "formats as Go's text/tabwriter" in
# std/tabwriter_test.xo sends generated input to internal/goref/tabwriter, which
# answers with Go's text/tabwriter; every answer must match. std/tabwriter is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=tabwriter --fuzz="formats as Go's text/tabwriter" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's text/tabwriter ${v} through internal/goref/tabwriter: 20,000 generated cases of the property test (tables of drawn cells under each setting and flag), every answer matched"
