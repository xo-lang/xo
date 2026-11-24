kind: stress
module: float16
result: pass
commit: 0fa190564
source: e404dad83b3ff566c944b9e8e11289f4fb23936843e07453c7efe29a7ddebf2b
date: 2026-11-24
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" float16
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m10s

Stress evidence (decision 0616): the program std/evidence/float16/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: float16 stress: 9339251372814 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- arm64 run 2: float16 stress: 9909075405364 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 2.0%), peak 6 MB, pass, 30m0s
- llvm run 1: float16 stress: 8562061929473 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- llvm run 2: float16 stress: 8465653025133 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: float16 stress: 567520748755 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 4154940954 allocations, 5m1s
