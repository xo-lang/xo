kind: interop
module: grpc
result: pass
commit: 948e8b2e4
source: 58f2d59c10a77d27112bf4c6dd9d8928be37c998f16311016a3a47d1fb1dc00e
date: 2026-12-06
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" grpc
measure: grpc-go v1.79.2 as the peer, both roles: TestGrpcInterop (Xo client to grpc-go server and grpc-go client to Xo server, plaintext and mutual TLS), TestGrpcHealthInterop and TestGrpcReflectInterop (every pairing), and TestGrpcFuzz (generated wire input read by std/grpc and grpc-go, compared; arm64), 9s

Interop evidence (decision 0769): std/evidence/grpc/interop/run.sh, the last 40 lines of its output.

```
--- PASS: TestGrpcInterop (3.62s)
--- PASS: TestGrpcHealthInterop (2.58s)
--- PASS: TestGrpcReflectInterop (2.66s)
PASS
ok  	github.com/xo-lang/xo/internal/stdtest	8.860s
measure: grpc-go v1.79.2 as the peer, both roles: TestGrpcInterop (Xo client to grpc-go server and grpc-go client to Xo server, plaintext and mutual TLS), TestGrpcHealthInterop and TestGrpcReflectInterop (every pairing), and TestGrpcFuzz (generated wire input read by std/grpc and grpc-go, compared; arm64)
```
