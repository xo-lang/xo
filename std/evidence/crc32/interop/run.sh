#!/bin/bash
# std/crc32's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop crc32` from the checkout's root with
# XO_CLI set. The real library: the property test "checksums and updates as Go's hash/crc32" in
# std/crc32_test.xo sends generated input to internal/goref/crc32, which
# answers with Go's hash/crc32; every answer must match. std/crc32 is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=crc32 --fuzz="checksums and updates as Go's hash/crc32" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/crc32 && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's hash/crc32 ${v} through internal/goref/crc32: 20,000 generated cases of the property test (IEEE, Castagnoli and Koopman checksums and incremental updates), every answer matched"
