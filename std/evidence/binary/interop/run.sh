#!/bin/bash
# std/binary's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop binary` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's encoding/binary" in
# std/binary_test.xo sends generated input to internal/goref/binary, which
# answers with Go's encoding/binary; every answer must match. std/binary is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=binary --fuzz="as Go's encoding/binary" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's encoding/binary ${v} through internal/goref/binary: 20,000 generated cases of the property test (puts, reads, uvarints and varints, cut and overlong input), every answer matched"
