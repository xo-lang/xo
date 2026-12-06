#!/bin/bash
# std/cookiejar's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop cookiejar` from the checkout's root with
# XO_CLI set. The real library: the property test "cookies answer as net/http/cookiejar" in
# std/cookiejar_test.xo sends generated input to internal/goref/cookiejar, which
# answers with Go's net/http/cookiejar over golang.org/x/net/publicsuffix; every answer must match. std/cookiejar is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=cookiejar --fuzz="cookies answer as net/http/cookiejar" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/net v[0-9][^ ]*' internal/goref/cookiejar/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/net version in internal/goref/cookiejar/go.mod"; exit 1; }
echo "measure: Go's net/http/cookiejar over golang.org/x/net/publicsuffix ${v} through internal/goref/cookiejar: 20,000 generated cases of the property test (Set-Cookie sequences and the cookies each URL gets), every answer matched"
