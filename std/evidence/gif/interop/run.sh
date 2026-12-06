#!/bin/bash
# std/gif's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop gif` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's image/gif" in
# std/gif_test.xo sends generated input to internal/goref/gif, which
# answers with Go's image/gif; every answer must match. std/gif is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=gif --fuzz="as Go's image/gif" --cases=2000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's image/gif ${v} through internal/goref/gif: 2,000 generated cases of the property test (written and mutated GIFs decoded), every answer matched"
