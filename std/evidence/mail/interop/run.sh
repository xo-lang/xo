#!/bin/bash
# std/mail's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop mail` from the checkout's root with
# XO_CLI set. The real library: the property test "parses addresses, lists, messages and dates as Go's net/mail" in
# std/mail_test.xo sends generated input to internal/goref/mail, which
# answers with Go's net/mail; every answer must match. std/mail is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=mail --fuzz="parses addresses, lists, messages and dates as Go's net/mail" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref/mail && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's net/mail ${v} through internal/goref/mail: 20,000 generated cases of the property test (addresses, address lists, messages and dates, malformed input), every answer matched"
