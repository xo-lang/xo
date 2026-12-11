#!/bin/bash
# std/width's interop evidence (decision 0769 item 1, task #1988), run by
# `go run ./scripts/stdproven interop width` from the checkout's root with
# XO_CLI set. The real library: the property test "as golang.org/x/text/width" in
# std/width_test.xo sends generated input to internal/goref/width, which
# answers with golang.org/x/text/width; every answer must match. std/width is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=width --fuzz="as golang.org/x/text/width" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/text v[0-9][^ ]*' internal/goref/width/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/text/width version in internal/goref/width/go.mod"; exit 1; }
echo "measure: golang.org/x/text/width ${v} through internal/goref/width: 20,000 generated cases of the property test (kinds, Fold, Narrow and Widen of generated text), every answer matched"
