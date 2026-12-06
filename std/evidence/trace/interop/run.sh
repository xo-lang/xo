#!/bin/bash
# std/trace's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop trace` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/trace_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with OpenTelemetry Go's propagation; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474)"
  "std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474)"
  "std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=trace --fuzz="$p" --cases=20000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'go.opentelemetry.io/otel v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no go.opentelemetry.io/otel version in internal/goref"; exit 1; }
echo "measure: OpenTelemetry Go's propagation ${v} through internal/goref: 20,000 generated cases of each of ${total} reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched"
