#!/bin/bash
# std/protowkt's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop protowkt` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/protowkt_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with protobuf-go's well known types; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "Value wire decodes and encodes as protobuf-go's structpb (task #1539)"
  "timestamp_of and duration_from_nanos are timestamppb.New and durationpb.New (task #1539)"
  "pack_any is anypb.New of a wrapper (task #1539)"
  "union_masks and intersect_masks are fieldmaskpb's Union and Intersect (task #1539)"
  "value_from_json is structpb.NewValue of what encoding/json decodes (task #1539)"
  "Timestamp and Duration is_valid, check_valid, as_time and as_nanos are timestamppb's and durationpb's (task #1539)"
  "FieldMask.normalize is fieldmaskpb's Normalize (task #1539)"
  "Value.to_json is structpb's AsInterface (task #1539)"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=protowkt --fuzz="$p" --cases=5000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(grep -hoE 'google.golang.org/protobuf v[0-9][^ ]*' internal/goref/*/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no google.golang.org/protobuf version in internal/goref"; exit 1; }
echo "measure: protobuf-go's well known types ${v} through internal/goref: 5,000 generated cases of each of ${total} reference properties (Value wire decodes and encodes as protobuf-go's structpb (task #1539); timestamp_of and duration_from_nanos are timestamppb.New and durationpb.New (task #1539); pack_any is anypb.New of a wrapper (task #1539); union_masks and intersect_masks are fieldmaskpb's Union and Intersect (task #1539); val...), every answer matched"
