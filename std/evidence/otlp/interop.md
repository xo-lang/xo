kind: interop
module: otlp
result: pass
commit: a977dbc47
source: 47be0aa6141c1ac7ab9f8f1dbf4b764d6ddb2f8afdb8ed71dc16b7737020f6c9
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" otlp
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/otlp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched
```
