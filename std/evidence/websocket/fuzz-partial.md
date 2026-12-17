kind: fuzz
module: websocket
result: partial
commit: bd45cebe9
source: 287ff5aa514c9a7fbfe1f44a5bce6f0288f9d94850c2dfde1ef7b4051f717fbb
date: 2026-12-17
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 2" websocket
measure: std/websocket_test.xo 105000 cases per backend, 2 backends (arm64,llvm), 53m20s in 1 shards, 0 mismatches
seeds: 602 to 622
cases: std/websocket_test.xo=105000
elapsed: 3199
shards: 1

Long fuzz evidence (decision 0616): every harness that names std/websocket, against Go's package, with fresh seeds of 5000 cases each.

- std/websocket_test.xo seed 602: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 603: 5000 cases on arm64,llvm, 2m15s
- std/websocket_test.xo seed 604: 5000 cases on arm64,llvm, 2m36s
- std/websocket_test.xo seed 605: 5000 cases on arm64,llvm, 2m36s
- std/websocket_test.xo seed 606: 5000 cases on arm64,llvm, 3m38s
- std/websocket_test.xo seed 607: 5000 cases on arm64,llvm, 2m29s
- std/websocket_test.xo seed 608: 5000 cases on arm64,llvm, 2m30s
- std/websocket_test.xo seed 609: 5000 cases on arm64,llvm, 2m14s
- std/websocket_test.xo seed 610: 5000 cases on arm64,llvm, 2m50s
- std/websocket_test.xo seed 611: 5000 cases on arm64,llvm, 2m49s
- std/websocket_test.xo seed 612: 5000 cases on arm64,llvm, 2m34s
- std/websocket_test.xo seed 613: 5000 cases on arm64,llvm, 2m19s
- std/websocket_test.xo seed 614: 5000 cases on arm64,llvm, 2m37s
- std/websocket_test.xo seed 615: 5000 cases on arm64,llvm, 2m17s
- std/websocket_test.xo seed 616: 5000 cases on arm64,llvm, 2m37s
- std/websocket_test.xo seed 617: 5000 cases on arm64,llvm, 2m12s
- std/websocket_test.xo seed 618: 5000 cases on arm64,llvm, 2m44s
- std/websocket_test.xo seed 619: 5000 cases on arm64,llvm, 2m38s
- std/websocket_test.xo seed 620: 5000 cases on arm64,llvm, 2m38s
- std/websocket_test.xo seed 621: 5000 cases on arm64,llvm, 2m25s
- std/websocket_test.xo seed 622: 5000 cases on arm64,llvm, 2m13s
