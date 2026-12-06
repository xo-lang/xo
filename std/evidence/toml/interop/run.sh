#!/bin/bash
# std/toml's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop toml` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/toml_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with github.com/pelletier/go-toml/v2; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/toml decodes generated TOML as go-toml into an any (task #1396)"
  "std/toml encodes generated JSON as go-toml's Marshal (task #1396)"
  "std/toml's strict decode reports go-toml's unknown field positions (task #1396)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=std/toml --fuzz="$p" --cases=5000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'github.com/pelletier/go-toml/v2 v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/pelletier/go-toml/v2 version in internal/goref"; exit 1; }
echo "measure: github.com/pelletier/go-toml/v2 ${v} through internal/goref: 5,000 generated cases of each of ${total} reference properties (std/toml decodes generated TOML as go-toml into an any (task #1396); std/toml encodes generated JSON as go-toml's Marshal (task #1396); std/toml's strict decode reports go-toml's unknown field positions (task #1396)), every answer matched"
