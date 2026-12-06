#!/bin/bash
# std/idna's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop idna` from the checkout's root with
# XO_CLI set. The real library: the property test "answers as x/net/idna" in
# std/idna_test.xo sends generated input to internal/goref/idna, which
# answers with golang.org/x/net/idna; every answer must match. std/idna is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=idna --fuzz="answers as x/net/idna" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/net v[0-9][^ ]*' internal/goref/idna/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/net/idna version in internal/goref/idna/go.mod"; exit 1; }
echo "measure: golang.org/x/net/idna ${v} through internal/goref/idna: 20,000 generated cases of the property test (ToASCII and ToUnicode of generated labels under each profile), every answer matched"
