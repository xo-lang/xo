#!/bin/bash
# std/bufio's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop bufio` from the checkout's root with
# XO_CLI set. The real library: the property test "reads answer as Go's bufio.Reader" in
# std/bufio_test.xo sends generated input to internal/goref/bufio, which
# answers with Go's bufio; every answer must match. std/bufio is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=bufio --fuzz="reads answer as Go's bufio.Reader" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/bufio && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's bufio ${v} through internal/goref/bufio: 20,000 generated cases of the property test (read, read_byte, read_line and read_until sequences over drawn buffers), every answer matched"
