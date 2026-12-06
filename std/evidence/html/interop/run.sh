#!/bin/bash
# std/html's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop html` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's html package" in
# std/html_test.xo sends generated input to internal/goref/html, which
# answers with Go's html package; every answer must match. std/html is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=html --fuzz="as Go's html package" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's html package ${v} through internal/goref/html: 20,000 generated cases of the property test (escapes and unescapes, entity references included), every answer matched"
