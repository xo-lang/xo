kind: interop
module: grpcreflect
result: pass
commit: c39bf2e3b
source: 67dd89783e22eb08214d66171874bf5216b7a00ea02a542ca830b262ace6b3f5
date: 2026-12-10
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" grpcreflect
measure: grpc-go's reflection server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (generated descriptors answer as grpc-go's reflection server (task #1449); hostile reflection messages decode as protobuf-go's (task #1519)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/grpcreflect/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: grpc-go's reflection server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (generated descriptors answer as grpc-go's reflection server (task #1449); hostile reflection messages decode as protobuf-go's (task #1519)), every answer matched
```
