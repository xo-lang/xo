#!/bin/bash
# std/htmlent's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop htmlent` from the checkout's root with
# XO_CLI set. The real library: the property test "lookups are Go's html entities" in
# std/htmlent_test.xo sends generated input to internal/goref/html, which
# answers with Go's html package (its entity table); every answer must match. std/htmlent is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=htmlent --fuzz="lookups are Go's html entities" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's html package (its entity table) ${v} through internal/goref/html: 20,000 generated cases of the property test (entity name lookups, with and without the semicolon), every answer matched"
