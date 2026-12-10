kind: interop
module: grpchealth
result: pass
commit: c39bf2e3b
source: f5881c2b935b364760665224db019dcdd7a82a1e30d93d720fc71afbca4810e7
date: 2026-12-10
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" grpchealth
measure: grpc-go's health server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (a drawn sequence of health operations answers as grpc-go's server (task #1449); hostile health messages decode as protobuf-go's (task #1519)), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/grpchealth/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: grpc-go's health server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (a drawn sequence of health operations answers as grpc-go's server (task #1449); hostile health messages decode as protobuf-go's (task #1519)), every answer matched
```
