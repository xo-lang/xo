#!/bin/bash
# std/random's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop random` from the checkout's root with
# XO_CLI set. The real library: the property test "draws as math/rand/v2" in
# std/random_test.xo sends generated input to internal/goref/random, which
# answers with Go's math/rand/v2 ChaCha8; every answer must match. std/random is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=random --fuzz="draws as math/rand/v2" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(cd internal/goref && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's math/rand/v2 ChaCha8 ${v} through internal/goref/random: 20,000 generated cases of the property test (draws from seeded generators with std's mappings), every answer matched"
