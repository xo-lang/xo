kind: interop
module: otlp
result: pass
commit: 5490e2dd4
source: 84a83b5055bc24e58a76b4bac1571dafa4ba3acf5e54f56ab5a8e1828d42a44d
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" otlp
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched, 9s

Interop evidence (decision 0769): std/evidence/otlp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: protobuf-go over the OpenTelemetry protos v1.11.1 through internal/goref: 2,000 generated cases of each of 2 reference properties (std/otlp encodes generated traces as protobuf-go marshals them (task #1448); std/otlp encodes generated metrics as protobuf-go marshals them (task #1473)), every answer matched
```
