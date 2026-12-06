#!/bin/bash
# std/base64's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop base64` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's encoding/base64" in
# std/base64_test.xo sends generated input to internal/goref/base64, which
# answers with Go's encoding/base64; every answer must match. std/base64 is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=base64 --fuzz="as Go's encoding/base64" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's encoding/base64 ${v} through internal/goref/base64: 20,000 generated cases of the property test (encodes and decodes in each alphabet, padded and not, malformed input), every answer matched"
