kind: interop
module: otlp
result: pass
commit: 576da87ed
source: 368b9c05a0971c0aad1a40d4e29a5d8156521f933f0eac55cbca8063484ce178
date: 2026-12-12
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" otlp
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/otlp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched
```
