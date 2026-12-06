#!/bin/bash
# std/norm's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop norm` from the checkout's root with
# XO_CLI set. The real library: the property test "as golang.org/x/text/unicode/norm" in
# std/norm_test.xo sends generated input to internal/goref/norm, which
# answers with golang.org/x/text/unicode/norm; every answer must match. std/norm is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=norm --fuzz="as golang.org/x/text/unicode/norm" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/text v[0-9][^ ]*' internal/goref/norm/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/text/unicode/norm version in internal/goref/norm/go.mod"; exit 1; }
echo "measure: golang.org/x/text/unicode/norm ${v} through internal/goref/norm: 20,000 generated cases of the property test (NFC, NFD, NFKC and NFKD of generated text), every answer matched"
