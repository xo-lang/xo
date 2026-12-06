#!/bin/bash
# std/cbor's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop cbor` from the checkout's root with
# XO_CLI set. The real library: the property test "reads, checks and re-encodes items as fxamacker/cbor" in
# std/cbor_test.xo sends generated input to internal/goref/cbor, which
# answers with github.com/fxamacker/cbor/v2; every answer must match. std/cbor is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=std/cbor --fuzz="reads, checks and re-encodes items as fxamacker/cbor" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'github.com/fxamacker/cbor/v2 v[0-9][^ ]*' internal/goref/cbor/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/fxamacker/cbor/v2 version in internal/goref/cbor/go.mod"; exit 1; }
echo "measure: github.com/fxamacker/cbor/v2 ${v} through internal/goref/cbor: 20,000 generated cases of the property test (items read, checked and re-encoded, mutated input), every answer matched"
