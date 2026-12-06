#!/bin/bash
# std/websocket's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop websocket` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/websocket_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with github.com/gorilla/websocket; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/websocket reads frames as gorilla's ReadMessage (task #1407)"
  "std/websocket writes frames as gorilla's WriteMessage (task #1407)"
  "std/websocket's client reads the message gorilla's does from one hostile server (task #1519)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=std/websocket --fuzz="$p" --cases=5000 --ref --real 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'github.com/gorilla/websocket v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/gorilla/websocket version in internal/goref"; exit 1; }
echo "measure: github.com/gorilla/websocket ${v} through internal/goref: 5,000 generated cases of each of ${total} reference properties (std/websocket reads frames as gorilla's ReadMessage (task #1407); std/websocket writes frames as gorilla's WriteMessage (task #1407); std/websocket's client reads the message gorilla's does from one hostile server (task #1519)), every answer matched"
