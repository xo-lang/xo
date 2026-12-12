kind: fuzz
module: debug
result: partial
commit: 7dba072b2
source: a06925255a1a539cfcae1dfdbc85829e5d471da0bb36bb154c4b133e18a2d30b
date: 2026-12-12
host: linux/arm64 host 4
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 4" debug
measure: std/debug_test.xo 30000 cases per backend, 2 backends (arm64,llvm), 1h38m44s in 2 shards, 0 mismatches
seeds: 222 to 227
cases: std/debug_test.xo=30000
elapsed: 5923
shards: 2

Long fuzz evidence (decision 0616): every harness that names std/debug, against Go's package, with fresh seeds of 5000 cases each.

- std/debug_test.xo seed 222: 5000 cases on arm64,llvm, 18m7s
- std/debug_test.xo seed 223: 5000 cases on arm64,llvm, 16m39s
- std/debug_test.xo seed 224: 5000 cases on arm64,llvm, 16m20s
- std/debug_test.xo seed 225: 5000 cases on arm64,llvm, 16m5s
- std/debug_test.xo seed 226: 5000 cases on arm64,llvm, 16m0s
- std/debug_test.xo seed 227: 5000 cases on arm64,llvm, 15m33s
