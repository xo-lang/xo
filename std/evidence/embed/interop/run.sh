#!/bin/bash
# std/embed's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop embed` from the checkout's root with
# XO_CLI set. The real library: the property test "with Go's fs." in
# std/embed_test.xo sends generated input to internal/goref/embed, which
# answers with Go's io/fs over embed.FS; every answer must match. std/embed is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=embed --fuzz="with Go's fs." --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's io/fs over embed.FS ${v} through internal/goref/embed: 5,000 generated cases of the property test (ReadFile, Sub, Glob and ReadDir of embedded trees), every answer matched"
