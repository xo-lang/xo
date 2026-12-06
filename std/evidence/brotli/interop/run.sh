#!/bin/bash
# std/brotli's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop brotli` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/brotli_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with github.com/andybalholm/brotli; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "encode is andybalholm/brotli's Writer at every quality and window (task #1361)"
  "decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361)"
  "a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539)"
  "a Decompressor fed a step at a time gives andybalholm/brotli's Reader bytes or error text (task #1539)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=brotli --fuzz="$p" --cases=300 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'github.com/andybalholm/brotli v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/andybalholm/brotli version in internal/goref"; exit 1; }
echo "measure: github.com/andybalholm/brotli ${v} through internal/goref: 300 generated cases of each of ${total} reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched"
