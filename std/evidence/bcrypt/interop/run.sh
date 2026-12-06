#!/bin/bash
# std/bcrypt's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop bcrypt` from the checkout's root with
# XO_CLI set. The real library: the property test "as golang.org/x/crypto/bcrypt" in
# std/bcrypt_test.xo sends generated input to internal/goref/bcrypt, which
# answers with golang.org/x/crypto/bcrypt; every answer must match. std/bcrypt is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=bcrypt --fuzz="as golang.org/x/crypto/bcrypt" --cases=300 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/crypto v[0-9][^ ]*' internal/goref/bcrypt/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/crypto version in internal/goref/bcrypt/go.mod"; exit 1; }
echo "measure: golang.org/x/crypto/bcrypt ${v} through internal/goref/bcrypt: 300 generated cases of the property test (hashes of fixed salts, compare and cost at low costs), every answer matched"
