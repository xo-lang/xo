kind: interop
module: otlp
result: pass
commit: 391c8c3f4
source: aba89484d78a5f458fefd2e5dae96c9c4c72776dd49542f0c94c4a07617f9d34
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" otlp
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched, 9s

Interop evidence (decision 0769): std/evidence/otlp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched
```
