kind: interop
module: grpchealth
result: pass
commit: e96a8edd2
source: 2b4714bfd96dac707893abd0d971c9612d6e89eb3ae4de1940188366adeeb3d7
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" grpchealth
measure: grpc-go's health server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (a drawn sequence of health operations answers as grpc-go's server (task #1449); hostile health messages decode as protobuf-go's (task #1519)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/grpchealth/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: grpc-go's health server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (a drawn sequence of health operations answers as grpc-go's server (task #1449); hostile health messages decode as protobuf-go's (task #1519)), every answer matched
```
