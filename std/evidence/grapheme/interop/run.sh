#!/bin/bash
# std/grapheme's interop evidence (decision 0769 item 1, task #1988), run by
# `go run ./scripts/stdproven interop grapheme` from the checkout's root with
# XO_CLI set. The real library: the property test "as github.com/rivo/uniseg" in
# std/grapheme_test.xo sends generated input to internal/goref/grapheme, which
# answers with github.com/rivo/uniseg; every answer must match. std/grapheme is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=grapheme --fuzz="as github.com/rivo/uniseg" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'github.com/rivo/uniseg v[0-9][^ ]*' internal/goref/grapheme/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/rivo/uniseg version in internal/goref/grapheme/go.mod"; exit 1; }
echo "measure: github.com/rivo/uniseg ${v} through internal/goref/grapheme: 20,000 generated cases of the property test (cluster ends, count and width of generated text), every answer matched"
