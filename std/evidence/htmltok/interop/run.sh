#!/bin/bash
# std/htmltok's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop htmltok` from the checkout's root with
# XO_CLI set. The real library: the property test "token streams answer as x/net/html's Tokenizer" in
# std/htmltok_test.xo sends generated input to internal/goref/htmltok, which
# answers with golang.org/x/net/html; every answer must match. std/htmltok is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=htmltok --fuzz="token streams answer as x/net/html's Tokenizer" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/net v[0-9][^ ]*' internal/goref/htmltok/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/net version in internal/goref/htmltok/go.mod"; exit 1; }
echo "measure: golang.org/x/net/html ${v} through internal/goref/htmltok: 20,000 generated cases of the property test (token streams of generated and mutated HTML), every answer matched"
