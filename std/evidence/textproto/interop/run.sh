#!/bin/bash
# std/textproto's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop textproto` from the checkout's root with
# XO_CLI set. The real library: the property test "std/textproto answers as
# Go's net/textproto" in std/testing_test.xo (module testing) sends generated input to internal/goref/textproto, which
# answers with Go's net/textproto; every answer must match. std/textproto is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=std/testing --fuzz="std/textproto answers as Go's net/textproto" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's net/textproto ${v} through internal/goref/textproto: 20,000 generated cases of the property test (header blocks, dot-encoded bodies and lines read and written), every answer matched"
