#!/bin/bash
# std/httpproxy's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop httpproxy` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/httpproxy_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with golang.org/x/net/http/httpproxy; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "proxy_func answers as golang.org/x/net's httpproxy"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=httpproxy --fuzz="$p" --cases=20000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'golang.org/x/net v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no golang.org/x/net version in internal/goref"; exit 1; }
echo "measure: golang.org/x/net/http/httpproxy ${v} through internal/goref: 20,000 generated cases of each of ${total} reference properties (proxy_func answers as golang.org/x/net's httpproxy), every answer matched"
