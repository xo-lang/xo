kind: interop
module: grpcreflect
result: pass
commit: a977dbc47
source: 783ada31540d1c73be6dc6009f7b9ec87b8c46374eed57c6000a235b99dc2a85
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" grpcreflect
measure: grpc-go's reflection server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (generated descriptors answer as grpc-go's reflection server (task #1449); hostile reflection messages decode as protobuf-go's (task #1519)), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/grpcreflect/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: grpc-go's reflection server and protobuf-go v1.85.0 through internal/goref: 2,000 generated cases of each of 2 reference properties (generated descriptors answer as grpc-go's reflection server (task #1449); hostile reflection messages decode as protobuf-go's (task #1519)), every answer matched
```
