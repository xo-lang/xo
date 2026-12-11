kind: fuzz
module: debug
result: partial
commit: 02975987d
source: ca1aeba536f7d6b604459e93aa1d07e50f7488999c00a4d92b76be565a22bf25
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 4" debug
measure: std/debug_test.xo 35000 cases per backend, 2 backends (arm64,llvm), 2h4m26s in 3 shards, 0 mismatches
seeds: 206 to 212
cases: std/debug_test.xo=35000
elapsed: 7465
shards: 3

Long fuzz evidence (decision 0616): every harness that names std/debug, against Go's package, with fresh seeds of 5000 cases each.

- std/debug_test.xo seed 206: 5000 cases on arm64,llvm, 19m14s
- std/debug_test.xo seed 207: 5000 cases on arm64,llvm, 18m35s
- std/debug_test.xo seed 208: 5000 cases on arm64,llvm, 18m24s
- std/debug_test.xo seed 209: 5000 cases on arm64,llvm, 18m17s
- std/debug_test.xo seed 210: 5000 cases on arm64,llvm, 17m23s
- std/debug_test.xo seed 211: 5000 cases on arm64,llvm, 16m18s
- std/debug_test.xo seed 212: 5000 cases on arm64,llvm, 16m17s
