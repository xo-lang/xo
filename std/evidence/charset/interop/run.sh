#!/bin/bash
# std/charset's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop charset` from the checkout's root with
# XO_CLI set. The real library: the property test "answers as golang.org/x/text" in
# std/charset_test.xo sends generated input to internal/goref/charset, which
# answers with golang.org/x/text/encoding; every answer must match. std/charset is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=charset --fuzz="answers as golang.org/x/text" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/text v[0-9][^ ]*' internal/goref/charset/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/text version in internal/goref/charset/go.mod"; exit 1; }
echo "measure: golang.org/x/text/encoding ${v} through internal/goref/charset: 20,000 generated cases of the property test (decodes and encodes in each charset, invalid input), every answer matched"
