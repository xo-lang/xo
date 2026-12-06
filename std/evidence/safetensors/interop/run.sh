#!/bin/bash
# std/safetensors's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop safetensors` from the checkout's root with
# XO_CLI set. The real library: the property test "loads a file as the format's rules say" in
# std/safetensors_test.xo sends generated input to internal/goref/safetensors, which
# answers with github.com/nlpodyssey/safetensors; every answer must match. std/safetensors is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=safetensors --fuzz="loads a file as the format's rules say" --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'github.com/nlpodyssey/safetensors v[0-9][^ ]*' internal/goref/safetensors/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/nlpodyssey/safetensors version in internal/goref/safetensors/go.mod"; exit 1; }
echo "measure: github.com/nlpodyssey/safetensors ${v} through internal/goref/safetensors: 5,000 generated cases of the property test (generated and hostile safetensors files loaded), every answer matched"
