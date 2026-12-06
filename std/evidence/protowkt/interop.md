kind: interop
module: protowkt
result: pass
commit: e96a8edd2
source: 63e107aab3666403a7a0c58e47c08138c819e660fabc1faba01a648b6472ee59
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" protowkt
measure: protobuf-go's well known types v1.36.12 through internal/goref: 5,000 generated cases of each of 8 reference properties (Value wire decodes and encodes as protobuf-go's structpb (task #1539); timestamp_of and duration_from_nanos are timestamppb.New and durationpb.New (task #1539); pack_any is anypb.New of a wrapper (task #1539); union_masks and intersect_masks are fieldmaskpb's Union and Intersect (task #1539); val...), every answer matched, 7s

Interop evidence (decision 0769): std/evidence/protowkt/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go's well known types v1.36.12 through internal/goref: 5,000 generated cases of each of 8 reference properties (Value wire decodes and encodes as protobuf-go's structpb (task #1539); timestamp_of and duration_from_nanos are timestamppb.New and durationpb.New (task #1539); pack_any is anypb.New of a wrapper (task #1539); union_masks and intersect_masks are fieldmaskpb's Union and Intersect (task #1539); val...), every answer matched
```
