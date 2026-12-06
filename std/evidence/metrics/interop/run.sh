#!/bin/bash
# std/metrics's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop metrics` from the checkout's root with
# XO_CLI set. The real library: the property test "open_metrics and protobuf is client_go" in
# std/metrics_test.xo sends generated input to internal/goref/metrics, which
# answers with github.com/prometheus/client_golang; every answer must match. std/metrics is a library, not
# a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=metrics --fuzz="open_metrics and protobuf is client_go" --cases=5000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -hoE 'github.com/prometheus/client_golang v[0-9][^ ]*' internal/goref/metrics/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no github.com/prometheus/client_golang version in internal/goref/metrics/go.mod"; exit 1; }
echo "measure: github.com/prometheus/client_golang ${v} through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched"
