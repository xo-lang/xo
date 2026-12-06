#!/bin/bash
# std/yaml's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop yaml` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/yaml_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with gopkg.in/yaml.v3; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/yaml decodes generated YAML as yaml.v3 into an any (task #1395)"
  "std/yaml encodes generated YAML as yaml.v3's Marshal (task #1395)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=std/yaml --fuzz="$p" --cases=5000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'gopkg.in/yaml.v3 v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no gopkg.in/yaml.v3 version in internal/goref"; exit 1; }
echo "measure: gopkg.in/yaml.v3 ${v} through internal/goref: 5,000 generated cases of each of ${total} reference properties (std/yaml decodes generated YAML as yaml.v3 into an any (task #1395); std/yaml encodes generated YAML as yaml.v3's Marshal (task #1395)), every answer matched"
