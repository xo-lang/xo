#!/bin/bash
# std/prelude's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop prelude` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/native/prelude_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with Go's math and strconv; every answer must
# match. The module names are fully qualified in the commands: a bare
# "testing" is ambiguous (native/testing and std/testing), and
# TestEvidenceStdModulesResolve checks every literal --std-module name.
set -u
set -o pipefail
total=0

out=$("$XO_CLI" test --std-module=native/prelude --fuzz="Float's math and parse give Go's bits, NaN payloads and signs included" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -8
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  echo "interop: the property \"Float's math and parse give Go's bits\" failed or ran nothing"
  exit 1
fi
total=$((total + 1))

out=$("$XO_CLI" test --std-module=std/testing --fuzz="Float.log, log2 and log1p answer Go's no-FMA math (reference internal/goref/math, task #1435)" --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -8
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  echo "interop: the property \"Float.log, log2 and log1p answer Go's no-FMA math\" failed or ran nothing"
  exit 1
fi
total=$((total + 1))

v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's math and strconv ${v} through internal/goref: 20,000 generated cases of each of ${total} reference properties (Float's math and parse give Go's bits, NaN payloads and signs included; Float.log, log2 and log1p answer Go's no-FMA math), every answer matched"
