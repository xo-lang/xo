#!/bin/bash
# std/compress's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop compress` from the checkout's root with
# XO_CLI set. The real library: the property test "read and write as Go's compress packages" in
# std/testing_test.xo sends generated input to internal/goref/compress, which
# answers with Go's compress/gzip, compress/flate and compress/zlib; every answer must match. std/compress is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=std/testing --fuzz="read and write as Go's compress packages" --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's compress/gzip, compress/flate and compress/zlib ${v} through internal/goref/compress: 5,000 generated cases of the property test (gzip, DEFLATE and zlib streams read (written and mutated) and written at each level), every answer matched"
