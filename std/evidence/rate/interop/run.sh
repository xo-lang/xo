#!/bin/bash
# std/rate's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop rate` from the checkout's root with
# XO_CLI set. The real library: the property test "gets x/time/rate's answers" in
# std/rate_test.xo sends generated input to internal/goref/rate, which
# answers with golang.org/x/time; every answer must match. std/rate is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=rate --fuzz="gets x/time/rate's answers" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'golang.org/x/time v[0-9][^ ]*' internal/goref/rate/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/time version in internal/goref/rate/go.mod"; exit 1; }
echo "measure: golang.org/x/time ${v} through internal/goref/rate: 20,000 generated cases of the property test (drawn limits, bursts and operation sequences), every answer matched"
