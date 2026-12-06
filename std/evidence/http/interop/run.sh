#!/bin/bash
# std/http's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop http` from the checkout's root with
# XO_CLI set. The real library: std/http's HTTP/1.1 reader is checked
# against Go's net/http through internal/goref/http by four property tests
# in std/native/llrt/http1_test.xo (the reader lives there): generated and
# mutated requests, responses, and both field blocks. Each property's every
# answer must match. std/http is a library, not a client or server of an
# external peer: the parser is the operation Go's package answers.
set -u
set -o pipefail
n=0
for t in "HTTP/1.1 request parsing" "HTTP/1.1 response parsing" "request head fields" "response head fields"; do
  out=$("$XO_CLI" test --std-module=native/llrt/http1 --fuzz="$t" --cases=20000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -12
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    exit 1
  fi
  n=$((n + 1))
done
v=$(cd internal/goref/http && go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's net/http ${v} through internal/goref/http: 20,000 generated cases of each of ${n} reference properties (HTTP/1.1 requests, responses and both head field blocks), every answer matched"
