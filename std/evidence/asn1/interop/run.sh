#!/bin/bash
# std/asn1's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop asn1` from the checkout's root with
# XO_CLI set. The real library: the property test "reads and writes DER as Go's encoding/asn1" in
# std/asn1_test.xo sends generated input to internal/goref/asn1, which
# answers with Go's encoding/asn1; every answer must match. std/asn1 is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=asn1 --fuzz="reads and writes DER as Go's encoding/asn1" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/asn1 && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's encoding/asn1 ${v} through internal/goref/asn1: 20,000 generated cases of the property test (DER values written and read, mutated input), every answer matched"
