#!/bin/bash
# std/jwt's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop jwt` from the checkout's root with
# XO_CLI set. The real library: the property test "answers as golang-jwt/jwt v5" in
# std/jwt_test.xo sends generated input to internal/goref/jwt, which
# answers with github.com/golang-jwt/jwt/v5; every answer must match. std/jwt is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=jwt --fuzz="answers as golang-jwt/jwt v5" --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'github.com/golang-jwt/jwt/v5 v[0-9][^ ]*' internal/goref/jwt/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/golang-jwt/jwt/v5 version in internal/goref/jwt/go.mod"; exit 1; }
echo "measure: github.com/golang-jwt/jwt/v5 ${v} through internal/goref/jwt: 5,000 generated cases of the property test (tokens signed, parsed and validated, mutated tokens), every answer matched"
