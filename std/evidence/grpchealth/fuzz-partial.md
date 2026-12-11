kind: fuzz
module: grpchealth
result: partial
commit: 02975987d
source: a0aad060618c72bfded60021c1176e4824725a76f044e5a081d5dd9b46a3e7b5
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 3" grpchealth
measure: std/grpchealth_test.xo 40000 cases per backend, 2 backends (arm64,llvm), 40s in 1 shards, 0 mismatches
seeds: 203 to 210
cases: std/grpchealth_test.xo=40000
elapsed: 39
shards: 1

Long fuzz evidence (decision 0616): every harness that names std/grpchealth, against Go's package, with fresh seeds of 5000 cases each.

- std/grpchealth_test.xo seed 203: 5000 cases on arm64,llvm, 23s
- std/grpchealth_test.xo seed 204: 5000 cases on arm64,llvm, 2s
- std/grpchealth_test.xo seed 205: 5000 cases on arm64,llvm, 2s
- std/grpchealth_test.xo seed 206: 5000 cases on arm64,llvm, 2s
- std/grpchealth_test.xo seed 207: 5000 cases on arm64,llvm, 3s
- std/grpchealth_test.xo seed 208: 5000 cases on arm64,llvm, 2s
- std/grpchealth_test.xo seed 209: 5000 cases on arm64,llvm, 2s
- std/grpchealth_test.xo seed 210: 5000 cases on arm64,llvm, 2s
