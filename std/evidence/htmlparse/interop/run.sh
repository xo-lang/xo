#!/bin/bash
# std/htmlparse's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop htmlparse` from the checkout's root with
# XO_CLI set. The real library: the property test "answers as golang.org/x/net/html" in
# std/htmlparse_test.xo sends generated input to internal/goref/htmlparse, which
# answers with golang.org/x/net/html; every answer must match. std/htmlparse is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=htmlparse --fuzz="answers as golang.org/x/net/html" --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/net v[0-9][^ ]*' internal/goref/htmlparse/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/net version in internal/goref/htmlparse/go.mod"; exit 1; }
echo "measure: golang.org/x/net/html ${v} through internal/goref/htmlparse: 5,000 generated cases of the property test (parse trees of generated and mutated HTML), every answer matched"
