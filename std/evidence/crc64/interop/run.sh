#!/bin/bash
# std/crc64's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop crc64` from the checkout's root with
# XO_CLI set. The real library: the property test "as Go's hash/crc64" in
# std/crc64_test.xo sends generated input to internal/goref/crc64, which
# answers with Go's hash/crc64; every answer must match. std/crc64 is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=crc64 --fuzz="as Go's hash/crc64" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's hash/crc64 ${v} through internal/goref/crc64: 20,000 generated cases of the property test (ISO and ECMA checksums and incremental updates), every answer matched"
