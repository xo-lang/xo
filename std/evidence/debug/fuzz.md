kind: fuzz
module: debug
result: pass
commit: 9ce80e695
source: ad886c27009edf0a2d31d4f08a33db38c273aafec67c81b46eb784d5985a7d26
date: 2026-11-24
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 20000 -hours 1 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 2" debug
measure: std/debug_test.xo 20000 cases per backend, 2 backends (arm64,llvm), 37m46s, 0 mismatches
seeds: 202 to 205

Long fuzz evidence (decision 0616): every harness that names std/debug, against Go's package, with fresh seeds of 5000 cases each.

- std/debug_test.xo seed 202: 5000 cases on arm64,llvm, 9m24s
- std/debug_test.xo seed 203: 5000 cases on arm64,llvm, 7m13s
- std/debug_test.xo seed 204: 5000 cases on arm64,llvm, 8m44s
- std/debug_test.xo seed 205: 5000 cases on arm64,llvm, 12m25s
