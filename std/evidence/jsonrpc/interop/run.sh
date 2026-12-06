#!/bin/bash
# std/jsonrpc's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop jsonrpc` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/jsonrpc_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with the MCP go-sdk's jsonrpc package; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/jsonrpc decodes as go-sdk's jsonrpc package (reference internal/goref/jsonrpc)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=jsonrpc --fuzz="$p" --cases=5000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'github.com/modelcontextprotocol/go-sdk v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/modelcontextprotocol/go-sdk version in internal/goref"; exit 1; }
echo "measure: the MCP go-sdk's jsonrpc package ${v} through internal/goref: 5,000 generated cases of each of ${total} reference properties (std/jsonrpc decodes as go-sdk's jsonrpc package (reference internal/goref/jsonrpc)), every answer matched"
