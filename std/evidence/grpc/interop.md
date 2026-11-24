kind: interop
module: grpc
result: pass
commit: 0aa10b587
source: f0a94496751991c4cf187cb33ae2ebce8d2a2c622e37e8aa7397410af35d4bf6
date: 2026-11-24
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" grpc
measure: grpc-go v1.79.2 as the peer, both roles: TestGrpcInterop (Xo client to grpc-go server and grpc-go client to Xo server, plaintext and mutual TLS), TestGrpcHealthInterop and TestGrpcReflectInterop (every pairing), and TestGrpcFuzz (generated wire input read by std/grpc and grpc-go, compared; arm64), 11s

Interop evidence (decision 0769): std/evidence/grpc/interop/run.sh, the last 40 lines of its output.

```
--- PASS: TestGrpcFuzz (3.54s)
--- PASS: TestGrpcInterop (2.42s)
--- PASS: TestGrpcHealthInterop (2.22s)
--- PASS: TestGrpcReflectInterop (2.36s)
PASS
ok  	github.com/xo-lang/xo/internal/stdtest	10.549s
measure: grpc-go v1.79.2 as the peer, both roles: TestGrpcInterop (Xo client to grpc-go server and grpc-go client to Xo server, plaintext and mutual TLS), TestGrpcHealthInterop and TestGrpcReflectInterop (every pairing), and TestGrpcFuzz (generated wire input read by std/grpc and grpc-go, compared; arm64)
```
