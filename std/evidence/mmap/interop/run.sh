#!/bin/bash
# std/mmap's interop evidence (decision 0769 item 1, task #1841), run by
# `go run ./scripts/stdproven interop mmap` from the checkout's root with
# XO_CLI set. The real library: the Go-reference property sends generated
# file bytes to internal/goref/mmap, which answers with Go's syscall.Mmap
# view; every answer must match.
set -u
set -o pipefail
total=0
props=(
  "a mapped slice reads the file's bytes, as Go's syscall.Mmap view holds them"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=mmap --run="$p" --cases=2000 --ref --real 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's syscall.Mmap ${v} through internal/goref/mmap: 2,000 generated cases of each of ${total} reference properties (a mapped slice reads the file's bytes), every answer matched"
