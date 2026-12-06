#!/bin/bash
# std/term's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop term` from the checkout's root with
# XO_CLI set. The real library: the property test "what x/term's Terminal does" in
# std/term_test.xo sends generated input to internal/goref/term, which
# answers with golang.org/x/term; every answer must match. std/term is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=term --fuzz="what x/term's Terminal does" --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/term v[0-9][^ ]*' internal/goref/term/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/term version in internal/goref/term/go.mod"; exit 1; }
echo "measure: golang.org/x/term ${v} through internal/goref/term: 5,000 generated cases of the property test (line editor keystrokes, answers and the bytes written), every answer matched"
