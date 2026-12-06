#!/bin/bash
# std/base32's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop base32` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's encoding/base32" in
# std/base32_test.xo sends generated input to internal/goref/base32, which
# answers with Go's encoding/base32; every answer must match. std/base32 is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=base32 --fuzz="as Go's encoding/base32" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's encoding/base32 ${v} through internal/goref/base32: 20,000 generated cases of the property test (encodes and decodes, standard and hex alphabets, padded and not, malformed input), every answer matched"
